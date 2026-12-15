package llm_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	llmclient "github.com/kitsada8621/sayspend-app/internal/infrastructure/llm"
	"github.com/kitsada8621/sayspend-app/internal/usecase/chat"
	"github.com/kitsada8621/sayspend-app/internal/usecase/llm"
)

// provider is a fake LLM server that answers its scripted responses in order.
type provider struct {
	*httptest.Server
	answers []answer
	asked   []asked
}

type answer struct {
	status int
	body   string
}

type asked struct {
	path   string
	header http.Header
	body   map[string]any
}

func newProvider(t *testing.T, answers ...answer) *provider {
	t.Helper()
	p := &provider{answers: answers}
	p.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := asked{path: r.URL.RequestURI(), header: r.Header}
		_ = json.NewDecoder(r.Body).Decode(&got.body)
		p.asked = append(p.asked, got)
		next := answer{status: 500}
		if len(p.answers) > 0 {
			next, p.answers = p.answers[0], p.answers[1:]
		}
		w.WriteHeader(next.status)
		_, _ = io.WriteString(w, next.body)
	}))
	t.Cleanup(p.Close)
	return p
}

func (p *provider) endpoint(name entity.LLMProvider, key string) llm.Endpoint {
	return llm.Endpoint{Provider: name, BaseURL: p.URL + "/v1", Model: "the-model", APIKey: key}
}

func events(data ...string) answer {
	var body strings.Builder
	for _, event := range data {
		body.WriteString("data: " + event + "\n\n")
	}
	return answer{status: 200, body: body.String()}
}

// want fails unless got, as JSON, holds exactly what wanted spells.
func want(t *testing.T, got any, wanted string) {
	t.Helper()
	var expected any
	if err := json.Unmarshal([]byte(wanted), &expected); err != nil {
		t.Fatalf("bad expectation %s: %v", wanted, err)
	}
	if !reflect.DeepEqual(got, expected) {
		raw, _ := json.Marshal(got)
		t.Errorf("got %s\nwant %s", raw, wanted)
	}
}

var lookup = []chat.Tool{{Name: "lookup", Description: "Looks up", Parameters: map[string]any{"type": "object"}}}

func question() []chat.Turn {
	return []chat.Turn{{Role: "system", Content: "Be brief."}, {Role: "user", Content: "How much?"}}
}

// ask runs one turn and returns what was written and called.
func ask(t *testing.T, endpoint llm.Endpoint, turns []chat.Turn, mayCall bool) (string, []chat.ToolCall, error) {
	t.Helper()
	var written strings.Builder
	calls, err := llmclient.NewClient().Reply(context.Background(), endpoint, turns, lookup, mayCall,
		func(text string) error { written.WriteString(text); return nil })
	return written.String(), calls, err
}

// answered is the history after the calls of one turn got their results.
func answered(said string, calls []chat.ToolCall, result string) []chat.Turn {
	turns := append(question(), chat.Turn{Role: "assistant", Content: said, ToolCalls: calls})
	for _, call := range calls {
		turns = append(turns, chat.Turn{Role: "tool", Content: result, ToolCallID: call.ID})
	}
	return turns
}

var claudeToolTurn = events(
	`{"type":"message_start","message":{"id":"msg_1"}}`,
	`{"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":"","signature":""}}`,
	`{"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"hm"}}`,
	`{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"sig-1"}}`,
	`{"type":"content_block_stop","index":0}`,
	`{"type":"content_block_start","index":1,"content_block":{"type":"text","text":""}}`,
	`{"type":"ping"}`,
	`{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":"Let me "}}`,
	`{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":"check."}}`,
	`{"type":"content_block_stop","index":1}`,
	`{"type":"content_block_start","index":2,"content_block":{"type":"tool_use","id":"toolu_1","name":"lookup","input":{}}}`,
	`{"type":"content_block_delta","index":2,"delta":{"type":"input_json_delta","partial_json":"{\"month\":"}}`,
	`{"type":"content_block_delta","index":2,"delta":{"type":"input_json_delta","partial_json":"\"2026-03\"}"}}`,
	`{"type":"content_block_stop","index":2}`,
	`{"type":"content_block_start","index":3,"content_block":{"type":"tool_use","id":"toolu_2","name":"lookup","input":{}}}`,
	`{"type":"content_block_stop","index":3}`,
	`{"type":"message_delta","delta":{"stop_reason":"tool_use"}}`,
	`{"type":"message_stop"}`,
)

func TestClaudeStreamsTextAndCallsTools(t *testing.T) {
	p := newProvider(t, claudeToolTurn, events(
		`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
		`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"100 baht."}}`,
		`{"type":"message_delta","delta":{"stop_reason":"end_turn"}}`,
		`{"type":"message_stop"}`,
	))
	endpoint := p.endpoint(entity.ProviderAnthropic, "the-key")

	written, calls, err := ask(t, endpoint, question(), true)

	if err != nil || written != "Let me check." || len(calls) != 2 {
		t.Fatalf("got %q %+v %v", written, calls, err)
	}
	if calls[0].ID != "toolu_1" || calls[0].Name != "lookup" || calls[0].Arguments != `{"month":"2026-03"}` ||
		calls[1].ID != "toolu_2" || calls[1].Arguments != `{}` {
		t.Errorf("calls = %+v", calls)
	}
	first := p.asked[0]
	if first.path != "/v1/messages" || first.header.Get("x-api-key") != "the-key" ||
		first.header.Get("anthropic-version") == "" || first.header.Get("Authorization") != "" {
		t.Errorf("asked %s %v", first.path, first.header)
	}
	want(t, first.body, `{"model":"the-model","max_tokens":16000,"stream":true,"system":"Be brief.",
		"messages":[{"role":"user","content":[{"type":"text","text":"How much?"}]}],
		"tools":[{"name":"lookup","description":"Looks up","input_schema":{"type":"object"}}]}`)

	// The thinking goes back as it came, and the results in one user message.
	written, calls, err = ask(t, endpoint, answered(written, calls, `{"total":"100"}`), false)

	if err != nil || written != "100 baht." || len(calls) != 0 {
		t.Fatalf("got %q %+v %v", written, calls, err)
	}
	want(t, p.asked[1].body["messages"], `[
		{"role":"user","content":[{"type":"text","text":"How much?"}]},
		{"role":"assistant","content":[
			{"type":"thinking","thinking":"hm","signature":"sig-1"},
			{"type":"text","text":"Let me check."},
			{"type":"tool_use","id":"toolu_1","name":"lookup","input":{"month":"2026-03"}},
			{"type":"tool_use","id":"toolu_2","name":"lookup","input":{}}]},
		{"role":"user","content":[
			{"type":"tool_result","tool_use_id":"toolu_1","content":"{\"total\":\"100\"}"},
			{"type":"tool_result","tool_use_id":"toolu_2","content":"{\"total\":\"100\"}"}]}]`)
	// The tools stay, or the history would be refused; calling them does not.
	want(t, p.asked[1].body["tool_choice"], `{"type":"none"}`)
}

func TestClaudeFailures(t *testing.T) {
	text := `{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"a"}}`
	for name, c := range map[string]struct {
		answer answer
		want   error
	}{
		"key refused":  {answer{401, `{"type":"error"}`}, llm.ErrKeyRefused},
		"overloaded":   {answer{529, `{}`}, llm.ErrFailed},
		"cut off":      {events(text), llm.ErrFailed},
		"error event":  {events(`{"type":"error","error":{"type":"overloaded_error"}}`, `{"type":"message_stop"}`), llm.ErrFailed},
		"refusal":      {events(`{"type":"message_delta","delta":{"stop_reason":"refusal"}}`, `{"type":"message_stop"}`), llm.ErrFailed},
		"not a stream": {answer{200, `<html></html>`}, llm.ErrFailed},
	} {
		p := newProvider(t, c.answer)
		if _, _, err := ask(t, p.endpoint(entity.ProviderAnthropic, "k"), question(), true); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestClaudeConnectionCheck(t *testing.T) {
	p := newProvider(t,
		answer{200, `{"type":"message","content":[],"stop_reason":"max_tokens"}`},
		answer{200, `<html></html>`},
		answer{401, `{}`},
	)
	endpoint := p.endpoint(entity.ProviderAnthropic, "the-key")
	client := llmclient.NewClient()

	for _, wanted := range []error{nil, llm.ErrFailed, llm.ErrKeyRefused} {
		if err := client.Check(context.Background(), endpoint); !errors.Is(err, wanted) {
			t.Errorf("got %v, want %v", err, wanted)
		}
	}
	if p.asked[0].path != "/v1/messages" || p.asked[0].header.Get("x-api-key") != "the-key" {
		t.Errorf("asked %s %v", p.asked[0].path, p.asked[0].header)
	}
}
