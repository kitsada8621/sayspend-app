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

// The Messages API of Anthropic.

const (
	anthropicBaseURL = "https://api.anthropic.com/v1"
	anthropicVersion = "2026-10-21"
	// The API requires a limit. Thinking counts towards it.
	anthropicMaxTokens = 16000
)

type claudeMessage struct {
	Role string `json:"role"`
	// Content holds blocks: maps built here, and raw ones that came from the model.
	Content []any `json:"content"`
}

// claudeBlock is a content block as it is streamed. Text, thinking and redacted thinking go
// back to the model exactly as they came.
type claudeBlock struct {
	Type      string `json:"type"`
	Text      string `json:"text,omitempty"`
	Thinking  string `json:"thinking,omitempty"`
	Signature string `json:"signature,omitempty"`
	Data      string `json:"data,omitempty"`
	ID        string `json:"id,omitempty"`
	Name      string `json:"name,omitempty"`
}

// MarshalJSON keeps the empty text of a thinking block, which the API asks for.
func (b claudeBlock) MarshalJSON() ([]byte, error) {
	type block claudeBlock
	if b.Type != "thinking" {
		return json.Marshal(block(b))
	}
	return json.Marshal(struct {
		block
		Thinking string `json:"thinking"`
	}{block(b), b.Thinking})
}

func anthropicURL(endpoint llm.Endpoint) string {
	return baseURL(endpoint, anthropicBaseURL) + "/messages"
}

func anthropicHeader(endpoint llm.Endpoint) http.Header {
	header := http.Header{}
	header.Set("anthropic-version", anthropicVersion)
	if endpoint.APIKey != "" {
		header.Set("x-api-key", endpoint.APIKey)
	}
	return header
}

func (c *Client) checkAnthropic(ctx context.Context, endpoint llm.Endpoint) error {
	var reply struct {
		Type string `json:"type"`
	}
	body := map[string]any{
		"model":      endpoint.Model,
		"max_tokens": 16,
		"messages":   []map[string]string{{"role": "user", "content": "ping"}},
	}
	if err := c.ask(ctx, anthropicURL(endpoint), anthropicHeader(endpoint), body, &reply); err != nil {
		return err
	}
	if reply.Type != "message" {
		return llm.ErrFailed
	}
	return nil
}

func anthropicBody(model string, turns []chat.Turn, tools []chat.Tool, mayCall bool) (map[string]any, error) {
	var system []string
	var messages []claudeMessage
	// Turns of one side that follow each other, such as tool results, are one message.
	add := func(role string, blocks ...any) {
		if len(blocks) == 0 {
			return
		}
		if last := len(messages) - 1; last >= 0 && messages[last].Role == role {
			messages[last].Content = append(messages[last].Content, blocks...)
			return
		}
		messages = append(messages, claudeMessage{Role: role, Content: blocks})
	}
	for _, turn := range turns {
		switch turn.Role {
		case "system":
			system = append(system, turn.Content)
		case "tool":
			add("user", map[string]any{"type": "tool_result", "tool_use_id": turn.ToolCallID, "content": turn.Content})
		default:
			blocks, err := claudeBlocks(turn)
			if err != nil {
				return nil, err
			}
			add(turn.Role, blocks...)
		}
	}

	body := map[string]any{
		"model": model, "max_tokens": anthropicMaxTokens, "stream": true,
		"system": strings.Join(system, "\n\n"), "messages": messages,
	}
	offered := make([]map[string]any, len(tools))
	for i, tool := range tools {
		offered[i] = map[string]any{"name": tool.Name, "description": tool.Description, "input_schema": tool.Parameters}
	}
	if len(offered) > 0 {
		body["tools"] = offered
		// History with tool calls is refused without the tools, so they stay.
		if !mayCall {
			body["tool_choice"] = map[string]string{"type": "none"}
		}
	}
	return body, nil
}

// claudeBlocks is the content of a turn. A call carries what the model wrote before it, and
// then that stands in for the text of the turn.
func claudeBlocks(turn chat.Turn) ([]any, error) {
	var calls []any
	echoed := false
	for _, call := range turn.ToolCalls {
		if call.Echo != nil {
			var before []json.RawMessage
			if err := json.Unmarshal(call.Echo, &before); err != nil {
				return nil, fmt.Errorf("decode the blocks before call %s: %w", call.ID, err)
			}
			echoed = true
			for _, block := range before {
				calls = append(calls, block)
			}
		}
		calls = append(calls, map[string]any{
			"type": "tool_use", "id": call.ID, "name": call.Name, "input": jsonObject(call.Arguments),
		})
	}
	if echoed || strings.TrimSpace(turn.Content) == "" {
		return calls, nil
	}
	return append([]any{claudeBlock{Type: "text", Text: turn.Content}}, calls...), nil
}

// jsonObject is the arguments of a call. A model can be cut off while writing them, and
// only a whole object can be sent back.
func jsonObject(arguments string) json.RawMessage {
	var object map[string]any
	if json.Unmarshal([]byte(arguments), &object) != nil || object == nil {
		return json.RawMessage("{}")
	}
	return json.RawMessage(arguments)
}

// claudeStream joins the parts that content blocks are streamed in.
type claudeStream struct {
	block claudeBlock
	// Builders, because appending strings part by part would copy them again and again.
	text, thinking, signature, arguments strings.Builder
	// before holds the blocks since the last call.
	before []claudeBlock
	calls  []chat.ToolCall
}

type claudeEvent struct {
	Type         string      `json:"type"`
	ContentBlock claudeBlock `json:"content_block"`
	Delta        struct {
		Type        string `json:"type"`
		Text        string `json:"text"`
		Thinking    string `json:"thinking"`
		Signature   string `json:"signature"`
		PartialJSON string `json:"partial_json"`
		StopReason  string `json:"stop_reason"`
	} `json:"delta"`
}

// readAnthropic reads the server-sent events of a message. It ends with message_stop.
func readAnthropic(body io.Reader, write func(string) error) ([]chat.ToolCall, error) {
	var s claudeStream
	err := events(body, func(data string) (bool, error) {
		var event claudeEvent
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			return false, llm.ErrFailed
		}
		switch event.Type {
		case "content_block_start":
			s.start(event.ContentBlock)
		case "content_block_delta":
			s.thinking.WriteString(event.Delta.Thinking)
			s.signature.WriteString(event.Delta.Signature)
			s.arguments.WriteString(event.Delta.PartialJSON)
			if event.Delta.Text != "" {
				s.text.WriteString(event.Delta.Text)
				return false, write(event.Delta.Text)
			}
		case "content_block_stop":
			return false, s.stop()
		case "message_delta":
			if event.Delta.StopReason == "refusal" {
				return false, llm.ErrFailed
			}
		case "message_stop":
			return true, nil
		case "error":
			return false, llm.ErrFailed
		}
		return false, nil
	})
	if err != nil {
		return nil, err
	}
	return s.calls, nil
}

func (s *claudeStream) start(block claudeBlock) {
	s.block = block
	s.text.Reset()
	s.thinking.Reset()
	s.signature.Reset()
	s.arguments.Reset()
}

func (s *claudeStream) stop() error {
	block := s.block
	block.Text += s.text.String()
	block.Thinking += s.thinking.String()
	block.Signature += s.signature.String()
	if block.Type != "tool_use" {
		// An empty text block would be refused when sent back.
		if block.Type != "text" || strings.TrimSpace(block.Text) != "" {
			s.before = append(s.before, block)
		}
		return nil
	}
	call := chat.ToolCall{ID: block.ID, Name: block.Name, Arguments: s.arguments.String()}
	if call.Arguments == "" {
		call.Arguments = "{}"
	}
	if len(s.before) > 0 {
		echo, err := json.Marshal(s.before)
		if err != nil {
			return err
		}
		call.Echo, s.before = echo, nil
	}
	s.calls = append(s.calls, call)
	return nil
}
