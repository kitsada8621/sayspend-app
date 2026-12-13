//go:build integration

package http_test

import (
	"bufio"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

// scriptedLLM is an OpenAI-compatible provider that answers each request with the next
// step of its script.
type scriptedLLM struct {
	*httptest.Server
	mu       sync.Mutex
	script   []func(w http.ResponseWriter, r *http.Request)
	requests []llmRequest
}

type llmRequest struct {
	Messages []struct {
		Role       string `json:"role"`
		Content    string `json:"content"`
		ToolCallID string `json:"tool_call_id"`
	} `json:"messages"`
	Tools []struct {
		Function struct {
			Name string `json:"name"`
		} `json:"function"`
	} `json:"tools"`
	Stream bool `json:"stream"`
}

func newScriptedLLM(t *testing.T) *scriptedLLM {
	t.Helper()
	f := &scriptedLLM{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var asked llmRequest
		_ = json.NewDecoder(r.Body).Decode(&asked)
		f.mu.Lock()
		f.requests = append(f.requests, asked)
		step := say("unscripted")
		if len(f.script) > 0 {
			step, f.script = f.script[0], f.script[1:]
		}
		f.mu.Unlock()
		step(w, r)
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *scriptedLLM) next(steps ...func(http.ResponseWriter, *http.Request)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.script = append(f.script, steps...)
}

func (f *scriptedLLM) asked() []llmRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.requests
}

func chunk(w http.ResponseWriter, delta any) {
	raw, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": delta}}})
	_, _ = io.WriteString(w, "data: "+string(raw)+"\n\n")
	w.(http.Flusher).Flush()
}

func say(parts ...string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, _ *http.Request) {
		for _, part := range parts {
			chunk(w, map[string]any{"content": part})
		}
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
	}
}

// useTool asks for one tool call, its arguments split over two chunks as providers do.
func useTool(name, arguments string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, _ *http.Request) {
		half := len(arguments) / 2
		chunk(w, map[string]any{"tool_calls": []any{map[string]any{
			"index": 0, "id": "call-1", "type": "function",
			"function": map[string]any{"name": name, "arguments": arguments[:half]},
		}}})
		chunk(w, map[string]any{"tool_calls": []any{map[string]any{
			"index": 0, "function": map[string]any{"arguments": arguments[half:]},
		}}})
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
	}
}

type conversationDTO struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type messageDTO struct {
	Role      string        `json:"role"`
	Content   string        `json:"content"`
	Proposals []proposalDTO `json:"proposals"`
}

type chatEvent struct {
	Type         string          `json:"type"`
	Status       string          `json:"status"`
	Text         string          `json:"text"`
	MessageID    string          `json:"messageId"`
	Conversation conversationDTO `json:"conversation"`
	Code         string          `json:"code"`
	Message      string          `json:"message"`
	Proposal     *proposalDTO    `json:"proposal"`
}

// chatter is a member with working LLM settings and Consent.
func (s *server) chatter(llm *scriptedLLM) *member {
	s.t.Helper()
	u := s.newUserIn(time.March)
	u.accept()
	u.expect("PUT", "/llm-settings", `{"provider":"openaiCompatible","baseUrl":"`+llm.URL+`/v1","model":"m"}`, 200)
	return u
}

func (u *member) newConversation() conversationDTO {
	u.s.t.Helper()
	var created conversationDTO
	if res := u.send("POST", "/conversations", "", &created); res.status != 201 {
		u.s.t.Fatalf("create conversation: %d %s", res.status, res.raw)
	}
	return created
}

func (u *member) conversations(query string) (titles []string, total int) {
	u.s.t.Helper()
	res := u.expect("GET", "/conversations"+query, "", 200)
	var page struct {
		Data []conversationDTO `json:"data"`
		Meta struct {
			TotalItems int `json:"totalItems"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(res.raw), &page); err != nil {
		u.s.t.Fatal(err)
	}
	for _, c := range page.Data {
		titles = append(titles, c.Title)
	}
	return titles, page.Meta.TotalItems
}

func (u *member) messages(id string) []messageDTO {
	u.s.t.Helper()
	var messages []messageDTO
	if res := u.send("GET", "/conversations/"+id+"/messages?pageSize=100", "", &messages); res.status != 200 {
		u.s.t.Fatalf("messages: %d %s", res.status, res.raw)
	}
	return messages
}

// ask sends a message and returns the events of the reply.
func (u *member) ask(id, content string) []chatEvent {
	u.s.t.Helper()
	body, _ := json.Marshal(map[string]string{"content": content})
	req := httptest.NewRequest("POST", "/api/v1/conversations/"+id+"/messages", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+u.token)
	req.Header.Set("Accept-Language", "en")
	res, err := u.s.app.Test(req, fiber.TestConfig{Timeout: 30 * time.Second})
	if err != nil {
		u.s.t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		u.s.t.Fatal(err)
	}
	if res.StatusCode != 200 {
		u.s.t.Fatalf("ask: %d %s", res.StatusCode, raw)
	}
	var events []chatEvent
	for line := range strings.SplitSeq(string(raw), "\n") {
		if data, ok := strings.CutPrefix(line, "data: "); ok {
			var event chatEvent
			if err := json.Unmarshal([]byte(data), &event); err != nil {
				u.s.t.Fatal(err)
			}
			events = append(events, event)
		}
	}
	return events
}

// trail is the events in short: statuses by name, deltas by text.
func trail(events []chatEvent) string {
	parts := make([]string, len(events))
	for i, e := range events {
		parts[i] = e.Type + ":" + e.Status + e.Text + e.Code
	}
	return strings.Join(parts, " | ")
}

func TestTheAgentAnswersFromTheMonthSummary(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	u.newIncome("Salary", "30000")
	llm.next(useTool("get_month_summary", `{"month":"2026-03"}`), say("รายรับ ", "30,000"))
	conversation := u.newConversation()

	events := u.ask(conversation.ID, "เดือนนี้ใช้ไปเท่าไหร่")

	want := "status:thinking | status:searching | status:writing | delta:รายรับ  | delta:30,000 | done:"
	if got := trail(events); got != want {
		t.Fatalf("events = %s", got)
	}
	done := events[len(events)-1]
	if done.MessageID == "" || done.Conversation.ID != conversation.ID || done.Conversation.Title != "เดือนนี้ใช้ไปเท่าไหร่" {
		t.Errorf("done = %+v", done)
	}
	asked := llm.asked()
	if len(asked) != 2 || !asked[0].Stream || len(asked[0].Tools) != 20 {
		t.Fatalf("requests = %+v", asked)
	}
	if first := asked[0].Messages; first[0].Role != "system" || first[len(first)-1].Content != "เดือนนี้ใช้ไปเท่าไหร่" {
		t.Errorf("messages = %+v", first)
	}
	result := asked[1].Messages[len(asked[1].Messages)-1]
	if result.Role != "tool" || result.ToolCallID != "call-1" || !strings.Contains(result.Content, `"income":"30000.00"`) {
		t.Errorf("tool result = %+v", result)
	}
	if got := u.messages(conversation.ID); len(got) != 2 || !reflect.DeepEqual(got[0], messageDTO{Role: "user", Content: "เดือนนี้ใช้ไปเท่าไหร่"}) ||
		!reflect.DeepEqual(got[1], messageDTO{Role: "assistant", Content: "รายรับ 30,000"}) {
		t.Errorf("stored = %+v", got)
	}

	// The next question carries what was said before.
	llm.next(say("ok"))
	u.ask(conversation.ID, "แล้วเดือนหน้า")
	history := llm.asked()[2].Messages
	if len(history) != 4 || history[2].Role != "assistant" || history[2].Content != "รายรับ 30,000" {
		t.Errorf("history = %+v", history)
	}
}

func TestToolsSeeOnlyTheAuthenticatedUser(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	mine, other := s.chatter(llm), s.chatter(llm)
	other.expect("POST", "/expenses", `{"name":"Secret","amount":"999","date":"2026-03-01"}`, 201)
	mine.expect("POST", "/expenses", `{"name":"Coffee","amount":"65","date":"2026-03-02"}`, 201)
	var theirs struct{ ID string }
	other.send("GET", "/me", "", &theirs)

	// Arguments that try to name another User are ignored, and bad ones are told to the model.
	llm.next(useTool("list_expenses", `{"userId":"`+theirs.ID+`","month":"2026-03"}`),
		useTool("list_expenses", `{"month":"March"}`), useTool("drop_table", `{}`), say("done"))
	events := mine.ask(mine.newConversation().ID, "list")

	if got := trail(events); !strings.HasSuffix(got, "delta:done | done:") {
		t.Fatalf("events = %s", got)
	}
	asked := llm.asked()
	result := func(i int) string { return asked[i].Messages[len(asked[i].Messages)-1].Content }
	if !strings.Contains(result(1), "Coffee") || !strings.Contains(result(1), `"totalAmount":"65.00"`) || strings.Contains(result(1), "Secret") {
		t.Errorf("listing = %s", result(1))
	}
	for i := 2; i <= 3; i++ {
		if !strings.Contains(result(i), `"error"`) {
			t.Errorf("result %d = %s", i, result(i))
		}
	}
}

func TestTheAgentGateLocksBeforeAnyStream(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.newUserIn(time.March)
	locked := func(conversation, message string) {
		t.Helper()
		paths := []string{"/conversations"}
		if conversation != "" {
			paths = append(paths, "/conversations/"+conversation+"/messages")
		}
		for _, path := range paths {
			body := ""
			if path != "/conversations" {
				body = `{"content":"hi"}`
			}
			if res := u.expect("POST", path, body, 403); res.Code != "FORBIDDEN" || res.Message != message {
				t.Errorf("%s: %s", path, res.raw)
			}
		}
	}
	const noSettings, noConsent = "Set up the LLM before chatting", "Accept the Consent first"

	locked("", noSettings)
	u.accept()
	locked("", noSettings)
	u.expect("PUT", "/llm-settings", `{"provider":"openaiCompatible","baseUrl":"`+llm.URL+`/v1","model":"m"}`, 200)
	conversation := u.newConversation()
	u.consent("DELETE", "")
	locked(conversation.ID, noConsent)

	// A cloud provider whose key was deleted is not usable.
	u.accept()
	u.expect("PUT", "/llm-settings", `{"provider":"openai","model":"m","apiKey":"`+firstKey+`"}`, 200)
	u.expect("DELETE", "/llm-settings/api-key", "", 200)
	locked(conversation.ID, noSettings)
	u.expect("PUT", "/llm-settings", `{"provider":"anthropic","model":"m","apiKey":"`+firstKey+`"}`, 200)

	if len(llm.asked()) != 0 || len(u.messages(conversation.ID)) != 0 {
		t.Error("a locked chat reached the provider or stored a message")
	}

	for _, provider := range []string{"anthropic", "gemini"} {
		u.expect("PUT", "/llm-settings", `{"provider":"`+provider+`","model":"m","apiKey":"`+firstKey+`"}`, 200)
		u.newConversation()
	}
}

func TestConversationsAreListedRenamedAndDeleted(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u, other := s.chatter(llm), s.chatter(llm)
	first, second := u.newConversation(), u.newConversation()
	long := strings.Repeat("ก", 39) + "  ข ค ง"
	llm.next(say("a"), say("b"))
	u.ask(second.ID, "  second\nquestion  ")
	s.now = s.now.Add(time.Minute)
	u.ask(first.ID, long)

	if titles, total := u.conversations(""); total != 2 || titles[0] != strings.Repeat("ก", 39) || titles[1] != "second question" {
		t.Errorf("titles = %q, total %d", titles, total)
	}
	if titles, total := u.conversations("?page=2&pageSize=1"); total != 2 || len(titles) != 1 || titles[0] != "second question" {
		t.Errorf("page 2 = %q", titles)
	}

	u.expect("PATCH", "/conversations/"+second.ID, `{"title":" "}`, 400)
	u.expect("PATCH", "/conversations/"+second.ID, `{"title":"`+strings.Repeat("x", 101)+`"}`, 400)
	u.expect("PATCH", "/conversations/"+second.ID, `{"title":" Renamed "}`, 200)
	for _, c := range []struct{ method, path, body string }{
		{"PATCH", "/conversations/" + second.ID, `{"title":"Theirs"}`},
		{"DELETE", "/conversations/" + second.ID, ""},
		{"GET", "/conversations/" + second.ID + "/messages", ""},
		{"POST", "/conversations/" + second.ID + "/messages", `{"content":"hi"}`},
	} {
		other.expect(c.method, c.path, c.body, 404)
	}
	for _, body := range []string{`{}`, `{"content":"  "}`, `{"content":"` + strings.Repeat("x", 4001) + `"}`} {
		u.expect("POST", "/conversations/"+second.ID+"/messages", body, 400)
	}

	u.expect("DELETE", "/conversations/"+first.ID, "", 200)
	u.expect("GET", "/conversations/"+first.ID+"/messages", "", 404)
	if titles, total := u.conversations(""); total != 1 || titles[0] != "Renamed" {
		t.Errorf("after delete = %q", titles)
	}
}

func TestAFailingProviderEndsTheStreamWithALocalizedError(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	llm.next(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, "secret detail of the provider")
	}, func(w http.ResponseWriter, _ *http.Request) {
		// The stream breaks off without its end mark.
		chunk(w, map[string]any{"content": "half"})
	})
	conversation := u.newConversation()

	events := u.ask(conversation.ID, "one")
	last := events[len(events)-1]
	if last.Type != "error" || last.Code != "BUSINESS_RULE_VIOLATION" || last.Message != "The provider refused the API key" {
		t.Errorf("events = %+v", events)
	}
	events = u.ask(conversation.ID, "two")
	if events[len(events)-1].Type != "error" {
		t.Errorf("events = %+v", events)
	}
	if got := u.messages(conversation.ID); len(got) != 3 || !reflect.DeepEqual(got[2], messageDTO{Role: "assistant", Content: "half"}) {
		t.Errorf("stored = %+v", got)
	}
}

func TestClosingTheConnectionStopsTheReplyAndKeepsThePart(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	stopped := make(chan struct{})
	llm.next(func(w http.ResponseWriter, r *http.Request) {
		chunk(w, map[string]any{"content": "Hello "})
		select {
		case <-r.Context().Done():
			close(stopped)
		case <-time.After(20 * time.Second):
		}
	})
	conversation := u.newConversation()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = s.app.Listener(listener, fiber.ListenConfig{DisableStartupMessage: true}) }()
	t.Cleanup(func() { _ = s.app.ShutdownWithTimeout(time.Second) })

	request, _ := http.NewRequest("POST", "http://"+listener.Addr().String()+"/api/v1/conversations/"+conversation.ID+"/messages",
		strings.NewReader(`{"content":"hi"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+u.token)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	if got := response.Header.Get("Content-Type"); got != "text/event-stream" {
		t.Fatalf("content type %q", got)
	}
	lines := bufio.NewScanner(response.Body)
	for lines.Scan() && !strings.Contains(lines.Text(), "Hello ") {
	}
	// One reply at a time per Conversation.
	u.expect("POST", "/conversations/"+conversation.ID+"/messages", `{"content":"again"}`, 409)
	_ = response.Body.Close()

	select {
	case <-stopped:
	case <-time.After(10 * time.Second):
		t.Fatal("generation went on after the client left")
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		got := u.messages(conversation.ID)
		if len(got) == 2 && reflect.DeepEqual(got[1], messageDTO{Role: "assistant", Content: "Hello "}) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("stored = %+v", got)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// sayThenUse writes text and asks for a tool in the same turn.
func sayThenUse(text, name string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		chunk(w, map[string]any{"content": text})
		useTool(name, `{}`)(w, r)
	}
}

func TestToolRoundsKeepTheirTextApartAndTheLastOneMustAnswer(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	llm.next(sayThenUse("Checking.", "get_month_summary"), say("| a |"))
	conversation := u.newConversation()

	u.ask(conversation.ID, "one")

	if got := u.messages(conversation.ID); got[1].Content != "Checking.\n\n| a |" {
		t.Errorf("stored = %q", got[1].Content)
	}

	again := useTool("get_month_summary", `{}`)
	llm.next(again, again, again, again, say("enough"))
	events := u.ask(conversation.ID, "two")
	asked := llm.asked()
	if !strings.HasSuffix(trail(events), "delta:enough | done:") || len(asked[len(asked)-1].Tools) != 0 || len(asked[len(asked)-2].Tools) != 20 {
		t.Errorf("events = %s", trail(events))
	}
}
