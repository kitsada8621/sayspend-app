package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/kitsada8621/sayspend-app/internal/usecase/chat"
	"github.com/kitsada8621/sayspend-app/internal/usecase/llm"
)

// The generateContent API of Gemini.

const geminiBaseURL = "https://generativelanguage.googleapis.com/v1beta"

type geminiContent struct {
	Role string `json:"role,omitempty"`
	// Parts holds maps built here, and raw ones that came from the model.
	Parts []any `json:"parts"`
}

type geminiCall struct {
	ID   string          `json:"id"`
	Name string          `json:"name"`
	Args json.RawMessage `json:"args"`
}

type geminiPart struct {
	Text string `json:"text"`
	// Thought marks text that is the model's reasoning, not its answer.
	Thought      bool        `json:"thought"`
	FunctionCall *geminiCall `json:"functionCall"`
}

func geminiURL(endpoint llm.Endpoint, method string) string {
	model := url.PathEscape(strings.TrimPrefix(endpoint.Model, "models/"))
	return baseURL(endpoint, geminiBaseURL) + "/models/" + model + ":" + method
}

func geminiHeader(endpoint llm.Endpoint) http.Header {
	header := http.Header{}
	// In a header and not in the URL, which servers on the way may log.
	if endpoint.APIKey != "" {
		header.Set("x-goog-api-key", endpoint.APIKey)
	}
	return header
}

func (c *Client) checkGemini(ctx context.Context, endpoint llm.Endpoint) error {
	var reply struct {
		Candidates []json.RawMessage `json:"candidates"`
	}
	body := map[string]any{"contents": []geminiContent{{Role: "user", Parts: []any{textPart("ping")}}}}
	if err := c.ask(ctx, geminiURL(endpoint, "generateContent"), geminiHeader(endpoint), body, &reply); err != nil {
		return err
	}
	if len(reply.Candidates) == 0 {
		return llm.ErrFailed
	}
	return nil
}

func textPart(text string) map[string]any { return map[string]any{"text": text} }

func geminiBody(turns []chat.Turn, tools []chat.Tool, mayCall bool) (map[string]any, error) {
	var system []any
	var contents []geminiContent
	// Turns of one side that follow each other, such as tool results, are one content.
	add := func(role string, parts ...any) {
		if len(parts) == 0 {
			return
		}
		if last := len(contents) - 1; last >= 0 && contents[last].Role == role {
			contents[last].Parts = append(contents[last].Parts, parts...)
			return
		}
		contents = append(contents, geminiContent{Role: role, Parts: parts})
	}
	// A result names the function it answers, which the call says.
	asked := map[string]geminiCall{}
	for _, turn := range turns {
		switch turn.Role {
		case "system":
			system = append(system, textPart(turn.Content))
		case "tool":
			call := asked[turn.ToolCallID]
			response := map[string]any{"name": call.Name, "response": map[string]any{"result": jsonValue(turn.Content)}}
			if call.ID != "" {
				response["id"] = call.ID
			}
			add("user", map[string]any{"functionResponse": response})
		default:
			role := "user"
			if turn.Role == "assistant" {
				role = "model"
			}
			var parts []any
			if turn.Content != "" {
				parts = append(parts, textPart(turn.Content))
			}
			for _, call := range turn.ToolCalls {
				// readGemini kept the part as it came, with the signature the API asks for.
				var part geminiPart
				if err := json.Unmarshal(call.Echo, &part); err != nil || part.FunctionCall == nil {
					return nil, fmt.Errorf("call %s has no function call part: %w", call.ID, llm.ErrFailed)
				}
				asked[call.ID] = *part.FunctionCall
				parts = append(parts, call.Echo)
			}
			add(role, parts...)
		}
	}

	body := map[string]any{"contents": contents}
	if len(system) > 0 {
		body["systemInstruction"] = geminiContent{Parts: system}
	}
	declared := make([]map[string]any, len(tools))
	for i, tool := range tools {
		declared[i] = map[string]any{"name": tool.Name, "description": tool.Description, "parametersJsonSchema": tool.Parameters}
	}
	if len(declared) > 0 {
		body["tools"] = []map[string]any{{"functionDeclarations": declared}}
		if !mayCall {
			body["toolConfig"] = map[string]any{"functionCallingConfig": map[string]string{"mode": "NONE"}}
		}
	}
	return body, nil
}

// jsonValue keeps a JSON result as JSON, and anything else as text.
func jsonValue(result string) any {
	if json.Valid([]byte(result)) {
		return json.RawMessage(result)
	}
	return result
}

// readGemini reads the server-sent events of a reply. It ends with a finish reason.
func readGemini(body io.Reader, write func(string) error) ([]chat.ToolCall, error) {
	var calls []chat.ToolCall
	err := events(body, func(data string) (bool, error) {
		var event struct {
			Candidates []struct {
				Content struct {
					Parts []json.RawMessage `json:"parts"`
				} `json:"content"`
				FinishReason string `json:"finishReason"`
			} `json:"candidates"`
			Error json.RawMessage `json:"error"`
		}
		if err := json.Unmarshal([]byte(data), &event); err != nil || event.Error != nil {
			return false, llm.ErrFailed
		}
		if len(event.Candidates) == 0 {
			return false, nil
		}
		candidate := event.Candidates[0]
		for _, raw := range candidate.Content.Parts {
			var part geminiPart
			if err := json.Unmarshal(raw, &part); err != nil {
				return false, llm.ErrFailed
			}
			if call := part.FunctionCall; call != nil {
				calls = append(calls, chat.ToolCall{
					ID: fmt.Sprintf("call-%d", len(calls)+1), Name: call.Name,
					Arguments: string(jsonObject(string(call.Args))), Echo: raw,
				})
				continue
			}
			if part.Text != "" && !part.Thought {
				if err := write(part.Text); err != nil {
					return false, err
				}
			}
		}
		switch candidate.FinishReason {
		case "":
			return false, nil
		case "STOP", "MAX_TOKENS":
			return true, nil
		}
		return false, llm.ErrFailed
	})
	if err != nil {
		return nil, err
	}
	return calls, nil
}
