//go:build integration

package http_test

import (
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// Made up for each run, so that the repository holds nothing that looks like a key.
var firstKey, otherKey = "sk-" + rand.Text(), "sk-" + rand.Text()

func masked(value string) string { return "sk-…" + value[len(value)-4:] }

// fakeLLM is an OpenAI-compatible server that records what it was asked.
type fakeLLM struct {
	*httptest.Server
	mu     sync.Mutex
	status int
	body   string
	paths  []string
	auths  []string
	models []string
	keys   []http.Header
}

func newFakeLLM(t *testing.T) *fakeLLM {
	t.Helper()
	f := &fakeLLM{status: 200, body: `{"choices":[{"message":{"role":"assistant","content":"pong"}}]}`}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var asked struct {
			Model string `json:"model"`
		}
		_ = json.Unmarshal(raw, &asked)
		f.mu.Lock()
		defer f.mu.Unlock()
		f.paths = append(f.paths, r.Method+" "+r.URL.Path)
		f.auths = append(f.auths, r.Header.Get("Authorization"))
		f.models = append(f.models, asked.Model)
		f.keys = append(f.keys, r.Header)
		if f.status >= 300 && f.status < 400 {
			w.Header().Set("Location", "/elsewhere")
		}
		w.WriteHeader(f.status)
		_, _ = io.WriteString(w, f.body)
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *fakeLLM) answer(status int, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.status, f.body = status, body
}

func (f *fakeLLM) settings(key string) string {
	body := `{"provider":"openaiCompatible","baseUrl":"` + f.URL + `/v1","model":"llama3"`
	if key != "" {
		body += `,"apiKey":"` + key + `"`
	}
	return body + `}`
}

type llmSettingsDTO struct {
	Provider     string  `json:"provider"`
	BaseURL      *string `json:"baseUrl"`
	Model        string  `json:"model"`
	HasAPIKey    bool    `json:"hasApiKey"`
	APIKeyMasked *string `json:"apiKeyMasked"`
}

type consentDTO struct {
	CurrentVersion string  `json:"currentVersion"`
	Accepted       bool    `json:"accepted"`
	AcceptedAt     *string `json:"acceptedAt"`
	WithdrawnAt    *string `json:"withdrawnAt"`
}

func (u *member) consent(method, body string) consentDTO {
	u.s.t.Helper()
	var consent consentDTO
	if res := u.send(method, "/consent", body, &consent); res.status != 200 {
		u.s.t.Fatalf("%s /consent: %d %s", method, res.status, res.raw)
	}
	return consent
}

func (u *member) accept() {
	u.s.t.Helper()
	current := u.consent("GET", "").CurrentVersion
	u.consent("POST", `{"version":"`+current+`"}`)
}

func (u *member) llmSettings() llmSettingsDTO {
	u.s.t.Helper()
	var settings llmSettingsDTO
	if res := u.send("GET", "/llm-settings", "", &settings); res.status != 200 {
		u.s.t.Fatalf("get settings: %d %s", res.status, res.raw)
	}
	return settings
}

func (u *member) expect(method, path, body string, status int) reply {
	u.s.t.Helper()
	res := u.send(method, path, body, nil)
	if res.status != status {
		u.s.t.Fatalf("%s %s %s: got %d %s, want %d", method, path, body, res.status, res.raw, status)
	}
	// No response and no log line may ever carry a key.
	for _, key := range []string{firstKey, otherKey} {
		if strings.Contains(res.raw, key) || strings.Contains(u.s.logs.String(), key) {
			u.s.t.Fatalf("%s %s leaks a key: %s", method, path, res.raw)
		}
	}
	return res
}

func TestConsentIsAcceptedAndWithdrawn(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.March)

	before := u.consent("GET", "")
	if before.CurrentVersion == "" || before.Accepted || before.AcceptedAt != nil || before.WithdrawnAt != nil {
		t.Fatalf("before = %+v", before)
	}
	u.expect("POST", "/consent", `{"version":"0.9"}`, 422)
	u.expect("POST", "/consent", `{}`, 400)

	accepted := u.consent("POST", `{"version":"`+before.CurrentVersion+`"}`)
	if !accepted.Accepted || accepted.AcceptedAt == nil {
		t.Fatalf("accepted = %+v", accepted)
	}
	// Accepting again keeps the first acceptance.
	again := u.consent("POST", `{"version":"`+before.CurrentVersion+`"}`)
	if *again.AcceptedAt != *accepted.AcceptedAt {
		t.Errorf("acceptedAt moved: %s -> %s", *accepted.AcceptedAt, *again.AcceptedAt)
	}

	withdrawn := u.consent("DELETE", "")
	if withdrawn.Accepted || withdrawn.WithdrawnAt == nil {
		t.Fatalf("withdrawn = %+v", withdrawn)
	}
	if got := u.consent("GET", ""); got.Accepted || got.WithdrawnAt == nil {
		t.Errorf("after withdrawal = %+v", got)
	}
	if got := u.consent("POST", `{"version":"`+before.CurrentVersion+`"}`); !got.Accepted || got.WithdrawnAt != nil {
		t.Errorf("accepted again = %+v", got)
	}
}

func TestLLMSettingsNeedConsent(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.March)
	llm := newFakeLLM(t)

	for _, c := range []struct{ method, path string }{{"PUT", "/llm-settings"}, {"POST", "/llm-settings/test"}} {
		u.expect(c.method, c.path, llm.settings(firstKey), 422)
	}
	u.accept()
	u.consent("DELETE", "")
	u.expect("PUT", "/llm-settings", llm.settings(firstKey), 422)
	u.expect("POST", "/llm-settings/test", llm.settings(firstKey), 422)
	if len(llm.paths) != 0 {
		t.Errorf("the provider was called without consent: %v", llm.paths)
	}
}

func TestLLMSettingsMaskKeepAndDeleteTheKey(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.March)
	u.accept()
	llm := newFakeLLM(t)

	if res := u.expect("GET", "/llm-settings", "", 200); strings.Contains(res.raw, `"data"`) {
		t.Errorf("unsaved settings = %s", res.raw)
	}
	u.expect("PUT", "/llm-settings", llm.settings(firstKey), 200)
	got := u.llmSettings()
	if got.Provider != "openaiCompatible" || got.Model != "llama3" || got.BaseURL == nil || *got.BaseURL != llm.URL+"/v1" ||
		!got.HasAPIKey || got.APIKeyMasked == nil || *got.APIKeyMasked != masked(firstKey) {
		t.Fatalf("saved = %+v", got)
	}

	// Without apiKey the stored one is kept, and is what a test sends.
	u.expect("PUT", "/llm-settings", llm.settings(""), 200)
	u.expect("POST", "/llm-settings/test", llm.settings(""), 200)
	if llm.paths[0] != "POST /v1/chat/completions" || llm.auths[0] != "Bearer "+firstKey || llm.models[0] != "llama3" {
		t.Fatalf("asked %v %v", llm.paths, llm.models)
	}

	// A test does not save.
	u.expect("POST", "/llm-settings/test", llm.settings(otherKey), 200)
	if got := u.llmSettings(); *got.APIKeyMasked != masked(firstKey) || llm.auths[1] != "Bearer "+otherKey {
		t.Errorf("after test = %+v", got)
	}
	u.expect("PUT", "/llm-settings", llm.settings(otherKey), 200)
	if got := u.llmSettings(); *got.APIKeyMasked != masked(otherKey) {
		t.Errorf("after change = %+v", got)
	}

	u.expect("DELETE", "/llm-settings/api-key", "", 200)
	u.expect("DELETE", "/llm-settings/api-key", "", 200)
	if got := u.llmSettings(); got.HasAPIKey || got.APIKeyMasked != nil || got.Model != "llama3" {
		t.Errorf("after delete = %+v", got)
	}
	// A local server needs no key.
	u.expect("POST", "/llm-settings/test", llm.settings(""), 200)
	if last := llm.auths[len(llm.auths)-1]; last != "" {
		t.Errorf("sent %q without a key", last)
	}

	// Another User sees nothing of it.
	other := s.newUserIn(time.March)
	if res := other.expect("GET", "/llm-settings", "", 200); strings.Contains(res.raw, `"data"`) {
		t.Errorf("another User sees %s", res.raw)
	}
}

// Otherwise whoever holds an access token could point the settings at their own server and read the key.
func TestStoredKeyIsNeverSentToAnotherEndpoint(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.March)
	u.accept()
	llm, thief := newFakeLLM(t), newFakeLLM(t)
	u.expect("PUT", "/llm-settings", llm.settings(firstKey), 200)

	for _, c := range []struct{ method, path, body string }{
		{"POST", "/llm-settings/test", thief.settings("")},
		{"PUT", "/llm-settings", thief.settings("")},
		{"PUT", "/llm-settings", `{"provider":"openai","model":"gpt"}`},
	} {
		res := u.expect(c.method, c.path, c.body, 400)
		if len(res.Errors) != 1 || res.Errors[0].Field != "apiKey" {
			t.Errorf("%s %s: %s", c.method, c.path, res.raw)
		}
	}
	if len(thief.paths) != 0 {
		t.Errorf("the other endpoint was called: %v", thief.paths)
	}
}

func TestLLMConnectionFailures(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.March)
	u.accept()
	llm := newFakeLLM(t)

	for _, c := range []struct {
		status  int
		body    string
		message string
	}{
		{401, `{"error":"bad key ` + firstKey + `"}`, "The provider refused the API key"},
		{404, `{"error":"no such model"}`, "The provider did not accept the request. Check the base URL and model"},
		{200, `<html></html>`, "The provider did not accept the request. Check the base URL and model"},
		{307, ``, "The provider did not accept the request. Check the base URL and model"},
	} {
		llm.answer(c.status, c.body)
		if res := u.expect("POST", "/llm-settings/test", llm.settings(firstKey), 422); res.Message != c.message {
			t.Errorf("%d: %s", c.status, res.raw)
		}
	}
	if len(llm.paths) != 4 {
		t.Errorf("a redirect was followed: %v", llm.paths)
	}

	llm.Close()
	if res := u.expect("POST", "/llm-settings/test", llm.settings(firstKey), 422); res.Message != "Cannot connect to the provider" {
		t.Error(res.raw)
	}
}

func TestLLMConnectionWorksForEveryCloudProvider(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.March)
	u.accept()

	for _, c := range []struct{ provider, path, header, reply string }{
		{"openai", "/v1/chat/completions", "Authorization", `{"choices":[{}]}`},
		{"anthropic", "/v1/messages", "x-api-key", `{"type":"message"}`},
		{"gemini", "/v1/models/m:generateContent", "x-goog-api-key", `{"candidates":[{}]}`},
	} {
		fake := newFakeLLM(t)
		fake.answer(200, c.reply)
		body := `{"provider":"` + c.provider + `","baseUrl":"` + fake.URL + `/v1","model":"m","apiKey":"` + firstKey + `"}`
		u.expect("POST", "/llm-settings/test", body, 200)
		if len(fake.paths) != 1 || fake.paths[0] != "POST "+c.path || !strings.HasSuffix(fake.keys[0].Get(c.header), firstKey) {
			t.Errorf("%s: asked %v", c.provider, fake.paths)
		}
		// What the provider says is never passed on, a key it echoes included.
		fake.answer(401, `{"error":"bad key `+firstKey+`"}`)
		if res := u.expect("POST", "/llm-settings/test", body, 422); res.Message != "The provider refused the API key" {
			t.Errorf("%s: %s", c.provider, res.raw)
		}
	}
}

func TestLLMSettingsValidation(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.March)
	u.accept()

	for body, field := range map[string]string{
		`{"model":"m","apiKey":"k"}`:                                                 "provider",
		`{"provider":"x","model":"m","apiKey":"k"}`:                                  "provider",
		`{"provider":"openai","model":" ","apiKey":"k"}`:                             "model",
		`{"provider":"openai","model":"m"}`:                                          "apiKey",
		`{"provider":"openai","model":"m","apiKey":""}`:                              "apiKey",
		`{"provider":"openai","model":"m","apiKey":"a b"}`:                           "apiKey",
		`{"provider":"openaiCompatible","model":"m"}`:                                "baseUrl",
		`{"provider":"openaiCompatible","model":"m","baseUrl":"file:///etc/passwd"}`: "baseUrl",
		`{"provider":"openaiCompatible","model":"m","baseUrl":"http://u:p@host/v1"}`: "baseUrl",
		`{"provider":"openaiCompatible","model":"m","baseUrl":"http://host/v1?k=1"}`: "baseUrl",
	} {
		res := u.expect("PUT", "/llm-settings", body, 400)
		if len(res.Errors) != 1 || res.Errors[0].Field != field || res.Errors[0].Message == "" {
			t.Errorf("%s: %s", body, res.raw)
		}
	}
	for _, c := range []call{
		{method: "GET", path: "/llm-settings"},
		{method: "PUT", path: "/llm-settings"},
		{method: "DELETE", path: "/llm-settings/api-key"},
		{method: "POST", path: "/llm-settings/test"},
		{method: "GET", path: "/consent"},
		{method: "POST", path: "/consent"},
		{method: "DELETE", path: "/consent"},
	} {
		if res := s.do(c); res.status != 401 {
			t.Errorf("%s %s without a token: %d", c.method, c.path, res.status)
		}
	}
}

func TestLLMTestIsRateLimitedPerUser(t *testing.T) {
	s := newServer(t)
	u, other := s.newUserIn(time.March), s.newUserIn(time.March)
	u.accept()
	other.accept()
	llm := newFakeLLM(t)

	for range 10 {
		u.expect("POST", "/llm-settings/test", llm.settings(""), 200)
	}
	u.expect("POST", "/llm-settings/test", llm.settings(""), 429)
	other.expect("POST", "/llm-settings/test", llm.settings(""), 200)
}
