//go:build integration

package http_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// toolResult has the agent of u call one tool, and returns what the model was told.
func (u *member) toolResult(llm *scriptedLLM, name, arguments string) string {
	u.s.t.Helper()
	llm.next(useTool(name, arguments), say("done"))
	before := len(llm.asked())
	events := u.ask(u.newConversation().ID, "go")
	asked := llm.asked()
	if len(asked) != before+2 {
		u.s.t.Fatalf("%s: events = %s", name, trail(events))
	}
	messages := asked[before+1].Messages
	return messages[len(messages)-1].Content
}

func wantResult(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("tool result:\n got %s\nwant %s", got, want)
	}
}

func TestTheAgentSumsExpensesByCategory(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	mine, other := s.chatter(llm), s.chatter(llm)
	food := s.newLabel("/categories", mine.token, "Food")
	secret := s.newLabel("/categories", other.token, "Secret")
	s.newExpense(mine.token, map[string]any{"name": "Rice", "amount": "50", "date": "2026-02-10", "categoryId": food.ID})
	s.newExpense(mine.token, map[string]any{"name": "Soup", "amount": "60.5", "date": "2026-03-01", "categoryId": food.ID})
	s.newExpense(mine.token, map[string]any{"name": "Bus", "amount": "20", "date": "2026-03-02"})
	s.newExpense(other.token, map[string]any{"name": "Theirs", "amount": "999", "date": "2026-03-01", "categoryId": secret.ID})

	wantResult(t, mine.toolResult(llm, "get_spending_by_category", `{}`),
		`{"categories":[{"category":"Food","amount":"60.50"},{"amount":"20.00"}],"from":"2026-03-01","to":"2026-03-31","totalAmount":"80.50"}`)
	wantResult(t, mine.toolResult(llm, "get_spending_by_category", `{"from":"2026-02-01","to":"2026-03-01"}`),
		`{"categories":[{"category":"Food","amount":"110.50"}],"from":"2026-02-01","to":"2026-03-01","totalAmount":"110.50"}`)
	for _, bad := range []string{`{"month":"March"}`, `{"from":"2026-03-01"}`, `{"from":"2026-03-02","to":"2026-03-01"}`} {
		if got := mine.toolResult(llm, "get_spending_by_category", bad); !strings.Contains(got, `"error"`) {
			t.Errorf("%s: %s", bad, got)
		}
	}
}

func TestTheAgentReadsIncomesAndLabels(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	mine, other := s.chatter(llm), s.chatter(llm)
	salary := mine.newIncome("Salary", "30000")
	other.newIncome("Secret pay", "999")
	s.newLabel("/categories", mine.token, "Food")
	s.newLabel("/categories", other.token, "Secret category")
	s.newLabel("/payment-methods", mine.token, "Cash")
	s.newLabel("/payment-methods", other.token, "Secret card")

	wantResult(t, mine.toolResult(llm, "list_incomes", `{}`),
		`{"incomes":[{"id":"`+salary.ID+`","name":"Salary","amount":"30000.00","active":true}],"page":1,"totalItems":1}`)
	wantResult(t, mine.toolResult(llm, "list_categories", `{}`),
		`{"categories":["Food"],"page":1,"totalItems":1}`)
	wantResult(t, mine.toolResult(llm, "list_payment_methods", `{}`),
		`{"page":1,"paymentMethods":["Cash"],"totalItems":1}`)
}

func TestTheAgentReadsFixedCostsAndOccurrences(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	mine, other := s.chatter(llm), s.chatter(llm)
	loan := mine.newLoan(3)
	mine.setOccurrence(loan.ID, time.March, `{"actualAmount":"410","paid":true}`)
	other.expect("POST", "/fixed-costs", `{"name":"Secret rent","amount":"999"}`, 201)

	wantResult(t, mine.toolResult(llm, "list_fixed_costs", `{}`),
		`{"fixedCosts":[{"id":"`+loan.ID+`","name":"Loan","amount":"400.00","active":true,"installmentCount":3,"installmentsPaid":1,"installmentsRemaining":2}],"page":1,"totalItems":1}`)
	wantResult(t, mine.toolResult(llm, "list_occurrences", `{}`),
		`{"month":"2026-03","occurrences":[{"fixedCostId":"`+loan.ID+`","name":"Loan","amount":"410.00","estimatedAmount":"400.00","actualAmount":"410.00","paid":true,"installmentNumber":1,"installmentCount":3,"installmentsRemaining":2}],"page":1,"totalItems":1}`)
	wantResult(t, mine.toolResult(llm, "list_occurrences", `{"month":"2026-04"}`),
		`{"month":"2026-04","occurrences":[{"fixedCostId":"`+loan.ID+`","name":"Loan","amount":"400.00","estimatedAmount":"400.00","paid":false,"installmentNumber":2,"installmentCount":3,"installmentsRemaining":2}],"page":1,"totalItems":1}`)
	if got := mine.toolResult(llm, "list_occurrences", `{"month":"soon"}`); !strings.Contains(got, `"error"`) {
		t.Errorf("bad month: %s", got)
	}
}

func TestTheAgentSearchesPastConversations(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	mine, other := s.chatter(llm), s.chatter(llm)
	// 18:00 UTC is already the next day in the app timezone.
	s.now = time.Date(2026, time.March, 1, 18, 0, 0, 0, time.UTC)
	llm.next(say("Noted the Rent is 100%"))
	mine.ask(mine.newConversation().ID, "ค่าเช่าบ้าน rent")
	s.now = s.now.Add(time.Minute)
	llm.next(say("ok"))
	long := strings.Repeat("ก", 300) + " RENT " + strings.Repeat("ข", 300)
	mine.ask(mine.newConversation().ID, long)
	llm.next(say("their rent"))
	other.ask(other.newConversation().ID, "secret rent ค่าเช่า 100%")
	s.now = s.now.Add(time.Minute)

	// The Conversation asking is not searched, though its question has the word too.
	llm.next(useTool("search_conversations", `{"text":" rent "}`), say("done"))
	before := len(llm.asked())
	mine.ask(mine.newConversation().ID, "what did I say about rent")
	messages := llm.asked()[before+1].Messages
	var found struct {
		Matches []struct {
			Conversation, Role, Date, Excerpt string
		}
		TotalItems int
	}
	if err := json.Unmarshal([]byte(messages[len(messages)-1].Content), &found); err != nil {
		t.Fatal(err)
	}
	if found.TotalItems != 3 || len(found.Matches) != 3 {
		t.Fatalf("found = %+v", found)
	}
	newest, reply := found.Matches[0], found.Matches[1]
	if newest.Role != "user" || newest.Date != "2026-03-02" || !strings.Contains(newest.Excerpt, "RENT") ||
		utf8.RuneCountInString(newest.Excerpt) != 300 {
		t.Errorf("newest = %+v", newest)
	}
	if reply.Role != "assistant" || reply.Excerpt != "Noted the Rent is 100%" || reply.Conversation != "ค่าเช่าบ้าน rent" {
		t.Errorf("reply = %+v", reply)
	}

	// The text is taken as it is, never as a pattern.
	if got := mine.toolResult(llm, "search_conversations", `{"text":"1_0%"}`); got != `{"matches":[],"page":1,"totalItems":0}` {
		t.Errorf("pattern = %s", got)
	}
	for _, bad := range []string{`{}`, `{"text":"  "}`} {
		if got := mine.toolResult(llm, "search_conversations", bad); !strings.Contains(got, `"error"`) {
			t.Errorf("%s: %s", bad, got)
		}
	}
}
