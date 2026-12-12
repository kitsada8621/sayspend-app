package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/usecase/chat"
	"github.com/kitsada8621/sayspend-app/internal/usecase/llm"
)

const (
	// The longest one streamed turn may take.
	replyTimeout   = 5 * time.Minute
	maxStreamBytes = 8 << 20
)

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

// Reply streams one turn of the model. See chat.Model.
func (c *Client) Reply(ctx context.Context, endpoint llm.Endpoint, turns []chat.Turn, tools []chat.Tool,
	write func(string) error,
) ([]chat.ToolCall, error) {
	body, err := chatBody(endpoint.Model, turns, tools)
	if err != nil {
		return nil, fmt.Errorf("encode chat request: %w", err)
	}
	timed, cancel := context.WithTimeout(ctx, replyTimeout)
	defer cancel()
	response, err := c.post(timed, c.streams, endpoint, body)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()

	calls, err := readStream(io.LimitReader(response.Body, maxStreamBytes), write)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return calls, err
}

func chatBody(model string, turns []chat.Turn, tools []chat.Tool) ([]byte, error) {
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
	return json.Marshal(body)
}

// readStream reads the server-sent events of a chat completion. A stream that ends without
// its end mark is a failed one.
func readStream(body io.Reader, write func(string) error) ([]chat.ToolCall, error) {
	var calls toolCalls
	lines := bufio.NewScanner(body)
	lines.Buffer(nil, maxResponseBytes)
	for lines.Scan() {
		data, ok := strings.CutPrefix(lines.Text(), "data:")
		if !ok {
			continue
		}
		data = strings.TrimSpace(data)
		if data == "[DONE]" {
			return calls.list(), nil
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
		if err := json.NewDecoder(bytes.NewReader([]byte(data))).Decode(&event); err != nil || event.Error != nil {
			return nil, llm.ErrFailed
		}
		if len(event.Choices) == 0 {
			continue
		}
		delta := event.Choices[0].Delta
		if delta.Content != "" {
			if err := write(delta.Content); err != nil {
				return nil, err
			}
		}
		for _, part := range delta.ToolCalls {
			calls.add(part)
		}
	}
	return nil, llm.ErrFailed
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

// post sends a chat completion request and returns a response only when it is a success.
func (c *Client) post(ctx context.Context, client *http.Client, endpoint llm.Endpoint, body []byte) (*http.Response, error) {
	baseURL := endpoint.BaseURL
	if baseURL == "" {
		baseURL = openAIBaseURL
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, llm.ErrUnreachable
	}
	request.Header.Set("Content-Type", "application/json")
	if endpoint.APIKey != "" {
		request.Header.Set("Authorization", "Bearer "+endpoint.APIKey)
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, llm.ErrUnreachable
	}
	switch response.StatusCode {
	case http.StatusOK:
		return response, nil
	case http.StatusUnauthorized, http.StatusForbidden:
		err = llm.ErrKeyRefused
	default:
		err = llm.ErrFailed
	}
	_ = response.Body.Close()
	return nil, err
}
