package llm_test

import (
	"context"
	"errors"
	"testing"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	llmclient "github.com/kitsada8621/sayspend-app/internal/infrastructure/llm"
	"github.com/kitsada8621/sayspend-app/internal/usecase/llm"
)

func TestGeminiStreamsTextAndCallsTools(t *testing.T) {
	p := newProvider(t, events(
		`{"candidates":[{"content":{"role":"model","parts":[{"text":"pondering","thought":true}]}}]}`,
		`{"candidates":[{"content":{"role":"model","parts":[{"text":"Let me "}]}}]}`,
		`{"candidates":[{"content":{"role":"model","parts":[{"text":"check."}]}}]}`,
		`{"candidates":[{"content":{"role":"model","parts":[`+
			`{"functionCall":{"id":"fc-1","name":"lookup","args":{"month":"2026-03"}},"thoughtSignature":"sig-1"},`+
			`{"functionCall":{"name":"lookup"}}]},"finishReason":"STOP"}]}`,
	), events(
		`{"candidates":[{"content":{"parts":[{"text":"100 baht."}]},"finishReason":"STOP"}]}`,
	))
	endpoint := p.endpoint(entity.ProviderGemini, "the-key")

	written, calls, err := ask(t, endpoint, question(), true)

	if err != nil || written != "Let me check." || len(calls) != 2 {
		t.Fatalf("got %q %+v %v", written, calls, err)
	}
	if calls[0].Name != "lookup" || calls[0].Arguments != `{"month":"2026-03"}` || calls[1].Arguments != `{}` ||
		calls[0].ID == calls[1].ID {
		t.Errorf("calls = %+v", calls)
	}
	first := p.asked[0]
	if first.path != "/v1/models/the-model:streamGenerateContent?alt=sse" ||
		first.header.Get("x-goog-api-key") != "the-key" || first.header.Get("Authorization") != "" {
		t.Errorf("asked %s %v", first.path, first.header)
	}
	want(t, first.body, `{"systemInstruction":{"parts":[{"text":"Be brief."}]},
		"contents":[{"role":"user","parts":[{"text":"How much?"}]}],
		"tools":[{"functionDeclarations":[
			{"name":"lookup","description":"Looks up","parametersJsonSchema":{"type":"object"}}]}]}`)

	written, calls, err = ask(t, endpoint, answered(written, calls, `{"total":"100"}`), false)

	if err != nil || written != "100 baht." || len(calls) != 0 {
		t.Fatalf("got %q %+v %v", written, calls, err)
	}
	// The calls go back as they came, signature included, and only a call that had an id
	// is answered with one.
	want(t, p.asked[1].body["contents"], `[
		{"role":"user","parts":[{"text":"How much?"}]},
		{"role":"model","parts":[{"text":"Let me check."},
			{"functionCall":{"id":"fc-1","name":"lookup","args":{"month":"2026-03"}},"thoughtSignature":"sig-1"},
			{"functionCall":{"name":"lookup"}}]},
		{"role":"user","parts":[
			{"functionResponse":{"id":"fc-1","name":"lookup","response":{"result":{"total":"100"}}}},
			{"functionResponse":{"name":"lookup","response":{"result":{"total":"100"}}}}]}]`)
	want(t, p.asked[1].body["toolConfig"], `{"functionCallingConfig":{"mode":"NONE"}}`)
}

const badGeminiKey = `{"error":{"code":400,"status":"INVALID_ARGUMENT","details":[{"reason":"API_KEY_INVALID"}]}}`

func TestGeminiFailures(t *testing.T) {
	text := `{"candidates":[{"content":{"parts":[{"text":"a"}]}}]}`
	for name, c := range map[string]struct {
		answer answer
		want   error
	}{
		"key refused":           {answer{403, `{}`}, llm.ErrKeyRefused},
		"key not valid":         {answer{400, badGeminiKey}, llm.ErrKeyRefused},
		"bad request":           {answer{400, `{"error":{"code":400}}`}, llm.ErrFailed},
		"cut off":               {events(text), llm.ErrFailed},
		"error event":           {events(`{"error":{"code":500}}`), llm.ErrFailed},
		"blocked prompt":        {events(`{"promptFeedback":{"blockReason":"SAFETY"}}`), llm.ErrFailed},
		"stopped by the filter": {events(`{"candidates":[{"finishReason":"SAFETY"}]}`), llm.ErrFailed},
	} {
		p := newProvider(t, c.answer)
		if _, _, err := ask(t, p.endpoint(entity.ProviderGemini, "k"), question(), true); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestGeminiConnectionCheck(t *testing.T) {
	p := newProvider(t,
		answer{200, `{"candidates":[{"finishReason":"STOP"}]}`},
		answer{200, `{}`},
		answer{400, badGeminiKey},
	)
	endpoint := p.endpoint(entity.ProviderGemini, "the-key")
	// The model list of the provider names models like this.
	endpoint.Model = "models/the-model"
	client := llmclient.NewClient()

	for _, wanted := range []error{nil, llm.ErrFailed, llm.ErrKeyRefused} {
		if err := client.Check(context.Background(), endpoint); !errors.Is(err, wanted) {
			t.Errorf("got %v, want %v", err, wanted)
		}
	}
	if p.asked[0].path != "/v1/models/the-model:generateContent" || p.asked[0].header.Get("x-goog-api-key") != "the-key" {
		t.Errorf("asked %s %v", p.asked[0].path, p.asked[0].header)
	}
}

// The model name is typed by the User and goes into the path.
func TestGeminiModelCannotLeaveItsPathSegment(t *testing.T) {
	p := newProvider(t, answer{200, `{"candidates":[{}]}`})
	endpoint := p.endpoint(entity.ProviderGemini, "k")
	endpoint.Model = "../../files?key=1"

	_ = llmclient.NewClient().Check(context.Background(), endpoint)

	if want := "/v1/models/..%2F..%2Ffiles%3Fkey=1:generateContent"; p.asked[0].path != want {
		t.Errorf("asked %s", p.asked[0].path)
	}
}
