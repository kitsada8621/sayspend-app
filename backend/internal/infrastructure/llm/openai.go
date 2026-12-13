package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/kitsada8621/sayspend-app/internal/usecase/chat"
	"github.com/kitsada8621/sayspend-app/internal/usecase/llm"
)

// OpenAI and most local servers share one chat protocol.

const openAIBaseURL = "https://api.openai.com/v1"

type wireCall struct {
	// Index says which call a streamed part belongs to. Not every provider sends it.
	Index    *int   `json:"index,omitempty"`
	ID       string `json:"id,omitempty"`
	Type     string `json:"type,omitempty"`
	Function struct {
		Name      string `json:"name,omitempty"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type wireMessage struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []wireCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

func (c *Client) checkOpenAI(ctx context.Context, endpoint llm.Endpoint) error {
	var reply struct {
		Choices []json.RawMessage `json:"choices"`
	}
	body := map[string]any{
		"model":    endpoint.Model,
		"messages": []map[string]string{{"role": "user", "content": "ping"}},
	}
	if err := c.ask(ctx, openAIURL(endpoint), openAIHeader(endpoint), body, &reply); err != nil {
		return err
	}
	if len(reply.Choices) == 0 {
		return llm.ErrFailed
	}
	return nil
}

func openAIURL(endpoint llm.Endpoint) string {
	return baseURL(endpoint, openAIBaseURL) + "/chat/completions"
}

func openAIHeader(endpoint llm.Endpoint) http.Header {
	header := http.Header{}
	if endpoint.APIKey != "" {
		header.Set("Authorization", "Bearer "+endpoint.APIKey)
	}
	return header
}

func openAIBody(model string, turns []chat.Turn, tools []chat.Tool) map[string]any {
	messages := make([]wireMessage, len(turns))
	for i, turn := range turns {
		messages[i] = wireMessage{Role: turn.Role, Content: turn.Content, ToolCallID: turn.ToolCallID}
		for _, call := range turn.ToolCalls {
			wire := wireCall{ID: call.ID, Type: "function"}
			wire.Function.Name, wire.Function.Arguments = call.Name, call.Arguments
			messages[i].ToolCalls = append(messages[i].ToolCalls, wire)
		}
	}
	offered := make([]map[string]any, len(tools))
	for i, tool := range tools {
		offered[i] = map[string]any{"type": "function", "function": map[string]any{
			"name": tool.Name, "description": tool.Description, "parameters": tool.Parameters,
		}}
	}
	body := map[string]any{"model": model, "messages": messages, "stream": true}
	// An empty list of tools is refused by some providers.
	if len(offered) > 0 {
		body["tools"] = offered
	}
	return body
}

// readStream reads the server-sent events of a chat completion. It ends with [DONE].
func readStream(body io.Reader, write func(string) error) ([]chat.ToolCall, error) {
	var calls toolCalls
	err := events(body, func(data string) (bool, error) {
		if data == "[DONE]" {
			return true, nil
		}
		var event struct {
			Choices []struct {
				Delta struct {
					Content   string     `json:"content"`
					ToolCalls []wireCall `json:"tool_calls"`
				} `json:"delta"`
			} `json:"choices"`
			Error json.RawMessage `json:"error"`
		}
		if err := json.Unmarshal([]byte(data), &event); err != nil || event.Error != nil {
			return false, llm.ErrFailed
		}
		if len(event.Choices) == 0 {
			return false, nil
		}
		delta := event.Choices[0].Delta
		if delta.Content != "" {
			if err := write(delta.Content); err != nil {
				return false, err
			}
		}
		for _, part := range delta.ToolCalls {
			calls.add(part)
		}
		return false, nil
	})
	if err != nil {
		return nil, err
	}
	return calls.list(), nil
}

// toolCalls joins the parts that tool calls are streamed in.
type toolCalls struct {
	calls []chat.ToolCall
	// Builders, because appending strings part by part would copy them again and again.
	arguments []*strings.Builder
	byIndex   map[int]int
}

func (t *toolCalls) add(part wireCall) {
	at := len(t.calls) - 1
	switch {
	case part.Index != nil:
		found, seen := t.byIndex[*part.Index]
		if !seen {
			at = t.start()
			if t.byIndex == nil {
				t.byIndex = map[int]int{}
			}
			t.byIndex[*part.Index] = at
		} else {
			at = found
		}
	// Without an index, a part that names a function or a new id starts the next call.
	case at < 0 || part.Function.Name != "" || (part.ID != "" && part.ID != t.calls[at].ID):
		at = t.start()
	}
	if part.ID != "" {
		t.calls[at].ID = part.ID
	}
	if part.Function.Name != "" {
		t.calls[at].Name = part.Function.Name
	}
	t.arguments[at].WriteString(part.Function.Arguments)
}

func (t *toolCalls) start() int {
	t.calls = append(t.calls, chat.ToolCall{ID: fmt.Sprintf("call-%d", len(t.calls)+1)})
	t.arguments = append(t.arguments, &strings.Builder{})
	return len(t.calls) - 1
}

func (t *toolCalls) list() []chat.ToolCall {
	for i := range t.calls {
		t.calls[i].Arguments = t.arguments[i].String()
	}
	return t.calls
}
