//go:build integration

package http_test

import (
	"encoding/json"
	"strings"
	"testing"
)

type proposalDTO struct {
	ID                         string `json:"id"`
	Entity                     string `json:"entity"`
	Action                     string `json:"action"`
	Status                     string `json:"status"`
	RequiresSecondConfirmation bool   `json:"requiresSecondConfirmation"`
	Targets                    []struct {
		ID     string         `json:"id"`
		Before map[string]any `json:"before"`
	} `json:"targets"`
	After       map[string]any `json:"after"`
	NewCategory *struct {
		Name string `json:"name"`
	} `json:"newCategory"`
	ResolvedAt string `json:"resolvedAt"`
}

// propose has the agent of u call a propose tool, and returns the card it showed.
func (u *member) propose(llm *scriptedLLM, tool, arguments string) (conversationID string, card proposalDTO) {
	u.s.t.Helper()
	llm.next(useTool(tool, arguments), say("Please confirm"))
	conversationID = u.newConversation().ID
	events := u.ask(conversationID, "go")
	for _, event := range events {
		if event.Type == "proposal" && event.Proposal != nil {
			return conversationID, *event.Proposal
		}
	}
	asked := llm.asked()
	messages := asked[len(asked)-1].Messages
	u.s.t.Fatalf("no proposal: %s, told %s", trail(events), messages[len(messages)-1].Content)
	return "", proposalDTO{}
}

// resolve confirms or cancels a Proposal and returns the response.
func (u *member) resolve(id, verb, body string, status int) (proposalDTO, reply) {
	u.s.t.Helper()
	res := u.expect("POST", "/proposals/"+id+"/"+verb, body, status)
	var envelope struct {
		Data proposalDTO `json:"data"`
	}
	if err := json.Unmarshal([]byte(res.raw), &envelope); err != nil {
		u.s.t.Fatal(err)
	}
	return envelope.Data, res
}

// card is the Proposal of the last message of a Conversation, as a reload shows it.
func (u *member) card(conversationID string) proposalDTO {
	u.s.t.Helper()
	messages := u.messages(conversationID)
	last := messages[len(messages)-1]
	if len(last.Proposals) != 1 {
		u.s.t.Fatalf("proposals = %+v", last)
	}
	return last.Proposals[0]
}

func (u *member) expenses() []expenseDTO {
	u.s.t.Helper()
	_, page, _ := u.s.listExpenses(u.token, "")
	return page.Data
}

func TestAProposedExpenseIsSavedOnlyOnConfirm(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	food := s.newLabel("/categories", u.token, "Food")

	conversation, card := u.propose(llm, "propose_create_expense", `{"name":"Coffee","amount":"65","category":"food"}`)
	if card.Entity != "expense" || card.Action != "create" || card.Status != "pending" || card.RequiresSecondConfirmation ||
		card.After["amount"] != "65.00" || card.After["date"] != "2026-03-15" || card.After["categoryId"] != food.ID || card.NewCategory != nil {
		t.Fatalf("card = %+v", card)
	}
	if got := u.expenses(); len(got) != 0 {
		t.Fatalf("saved before confirm: %+v", got)
	}

	confirmed, _ := u.resolve(card.ID, "confirm", "", 200)
	if confirmed.Status != "confirmed" || confirmed.ResolvedAt == "" {
		t.Errorf("confirmed = %+v", confirmed)
	}
	if got := u.expenses(); len(got) != 1 || got[0].Name != "Coffee" || got[0].Amount != "65.00" {
		t.Errorf("expenses = %+v", got)
	}
	if reloaded := u.card(conversation); reloaded.Status != "confirmed" {
		t.Errorf("reloaded = %+v", reloaded)
	}

	// A Proposal is resolved once.
	u.resolve(card.ID, "confirm", "", 409)
	u.resolve(card.ID, "cancel", "", 409)
	if got := u.expenses(); len(got) != 1 {
		t.Errorf("saved twice: %+v", got)
	}
}

func TestACancelledProposalChangesNothing(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)

	conversation, card := u.propose(llm, "propose_create_expense", `{"name":"Coffee","amount":"65"}`)
	cancelled, _ := u.resolve(card.ID, "cancel", "", 200)
	if cancelled.Status != "cancelled" {
		t.Errorf("cancelled = %+v", cancelled)
	}
	u.resolve(card.ID, "confirm", "", 409)
	if got := u.expenses(); len(got) != 0 {
		t.Errorf("expenses = %+v", got)
	}
	if reloaded := u.card(conversation); reloaded.Status != "cancelled" {
		t.Errorf("reloaded = %+v", reloaded)
	}

	// The model is told what became of its earlier cards.
	llm.next(say("ok"))
	u.ask(conversation, "again")
	asked := llm.asked()
	history, _ := json.Marshal(asked[len(asked)-1].Messages)
	if !strings.Contains(string(history), "cancelled") {
		t.Errorf("history = %s", history)
	}
}

func TestAProposedUpdateChangesOnlyWhatItNames(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	expense := s.newExpense(u.token, map[string]any{"name": "Coffee", "amount": "65", "date": "2026-03-01"})

	_, card := u.propose(llm, "propose_update_expense", `{"id":"`+expense.ID+`","amount":"70"}`)
	if card.Action != "update" || len(card.Targets) != 1 || card.Targets[0].ID != expense.ID ||
		card.Targets[0].Before["amount"] != "65.00" || card.After["amount"] != "70.00" || card.After["name"] != "Coffee" {
		t.Fatalf("card = %+v", card)
	}

	// What the User changed meanwhile is kept.
	s.writeExpense("PUT", "/expenses/"+expense.ID, u.token, map[string]any{"name": "Latte", "amount": "65", "date": "2026-03-01"})
	confirmed, _ := u.resolve(card.ID, "confirm", "", 200)
	if got := u.expenses(); len(got) != 1 || got[0].Name != "Latte" || got[0].Amount != "70.00" {
		t.Errorf("expenses = %+v", got)
	}
	// The card shows this change only, not the rename it did not make.
	if before := confirmed.Targets[0].Before; before["name"] != "Latte" || before["amount"] != "65.00" {
		t.Errorf("before = %+v", before)
	}
}

// The form was filled when the change was proposed, so what it left alone may be out of date.
func TestAnEditedUpdateKeepsWhatTheUserChangedMeanwhile(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	expense := s.newExpense(u.token, map[string]any{"name": "Coffee", "amount": "65", "date": "2026-03-01"})

	_, card := u.propose(llm, "propose_update_expense", `{"id":"`+expense.ID+`","amount":"70"}`)
	s.writeExpense("PUT", "/expenses/"+expense.ID, u.token, map[string]any{"name": "Latte", "amount": "65", "date": "2026-03-01"})
	// The User changes the date in the form, and leaves the old name and the proposed amount.
	u.resolve(card.ID, "confirm", `{"after":{"name":"Coffee","amount":"70","date":"2026-03-02"}}`, 200)

	got := u.expenses()
	if len(got) != 1 || got[0].Name != "Latte" || got[0].Amount != "70.00" || got[0].Date != "2026-03-02" {
		t.Errorf("expenses = %+v", got)
	}
}

// Domain scenario 8, and a target that is gone.
func TestAStaleProposalStaysPending(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	food := s.newLabel("/categories", u.token, "Food")
	expense := s.newExpense(u.token, map[string]any{"name": "Coffee", "amount": "65", "date": "2026-03-01"})

	first, create := u.propose(llm, "propose_create_expense", `{"name":"Rice","amount":"50","category":"Food"}`)
	second, update := u.propose(llm, "propose_update_expense", `{"id":"`+expense.ID+`","amount":"70"}`)
	third, rename := u.propose(llm, "propose_update_category", `{"name":"Food","newName":"Meals"}`)
	u.expect("DELETE", "/categories/"+food.ID, "", 200)
	u.expect("DELETE", "/expenses/"+expense.ID, "", 200)

	for conversation, id := range map[string]string{first: create.ID, second: update.ID, third: rename.ID} {
		_, res := u.resolve(id, "confirm", "", 422)
		if res.Code != "BUSINESS_RULE_VIOLATION" {
			t.Errorf("code = %s", res.raw)
		}
		if got := u.card(conversation); got.Status != "pending" {
			t.Errorf("status = %+v", got)
		}
	}
	if got := u.expenses(); len(got) != 0 {
		t.Errorf("expenses = %+v", got)
	}
}

func TestAProposalMayCreateItsCategory(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)

	_, card := u.propose(llm, "propose_create_expense", `{"name":"Coffee","amount":"65","category":"Drinks"}`)
	if card.NewCategory == nil || card.NewCategory.Name != "Drinks" || card.After["categoryId"] != nil {
		t.Fatalf("card = %+v", card)
	}
	if got := s.listLabelNames("/categories", u.token); len(got) != 0 {
		t.Fatalf("created before confirm: %v", got)
	}
	u.resolve(card.ID, "confirm", "", 200)
	got := u.expenses()
	if len(got) != 1 || got[0].Category == nil || got[0].Category.Name != "Drinks" {
		t.Errorf("expenses = %+v", got)
	}

	// An update creates one too, and an existing one of that name is used.
	_, move := u.propose(llm, "propose_update_expense", `{"id":"`+got[0].ID+`","category":"Cafe"}`)
	cafe := s.newLabel("/categories", u.token, "cafe")
	u.resolve(move.ID, "confirm", "", 200)
	if got := u.expenses(); got[0].Category == nil || got[0].Category.ID != cafe.ID {
		t.Errorf("expenses = %+v", got)
	}
}

func TestProposedCategories(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)

	_, create := u.propose(llm, "propose_create_category", `{"name":"Food"}`)
	u.resolve(create.ID, "confirm", "", 200)
	_, rename := u.propose(llm, "propose_update_category", `{"name":"food","newName":"Meals"}`)
	if rename.Entity != "category" || rename.Targets[0].Before["name"] != "Food" || rename.After["name"] != "Meals" {
		t.Fatalf("card = %+v", rename)
	}
	u.resolve(rename.ID, "confirm", "", 200)
	if got := s.listLabelNames("/categories", u.token); len(got) != 1 || got[0] != "Meals" {
		t.Errorf("categories = %v", got)
	}
}

func TestAProposalCanBeEditedOnConfirm(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)

	conversation, card := u.propose(llm, "propose_create_expense", `{"name":"Coffee","amount":"65","category":"Drinks"}`)
	_, res := u.resolve(card.ID, "confirm", `{"after":{"name":"Tea","amount":"0","date":"2026-03-02"}}`, 400)
	if !strings.Contains(res.raw, `"after.amount"`) {
		t.Errorf("errors = %s", res.raw)
	}
	confirmed, _ := u.resolve(card.ID, "confirm",
		`{"after":{"name":"Tea","amount":"40","date":"2026-03-02","paid":true},"newCategory":{"name":"Hot"}}`, 200)
	got := u.expenses()
	if len(got) != 1 || got[0].Name != "Tea" || got[0].Amount != "40.00" || !got[0].Paid ||
		got[0].Category == nil || got[0].Category.Name != "Hot" {
		t.Errorf("expenses = %+v", got)
	}
	if confirmed.After["name"] != "Tea" || u.card(conversation).After["amount"] != "40.00" {
		t.Errorf("card = %+v", confirmed)
	}
}

func TestBadProposalsAreToldToTheModel(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	mine, other := s.chatter(llm), s.chatter(llm)
	theirs := s.newExpense(other.token, map[string]any{"name": "Theirs", "amount": "9", "date": "2026-03-01"})
	own := s.newExpense(mine.token, map[string]any{"name": "Own", "amount": "9", "date": "2026-03-01"})
	s.newLabel("/categories", mine.token, "Food")

	for tool, arguments := range map[string][]string{
		"propose_create_expense": {
			`{"name":"Coffee","amount":"0"}`, `{"amount":"5"}`, `{"name":"Coffee","amount":"5","date":"soon"}`,
			`{"name":"Coffee","amount":"5","paymentMethod":"Gold"}`,
		},
		"propose_update_expense": {
			`{"id":"` + theirs.ID + `","amount":"1"}`, `{"id":"nope","amount":"1"}`, `{"id":"` + own.ID + `"}`,
		},
		"propose_create_category": {`{"name":""}`, `{"name":"FOOD"}`},
		"propose_update_category": {`{"name":"Missing","newName":"X"}`},
	} {
		for _, bad := range arguments {
			if got := mine.toolResult(llm, tool, bad); !strings.Contains(got, `"error"`) {
				t.Errorf("%s %s: %s", tool, bad, got)
			}
		}
	}
}

func TestUsersCannotResolveEachOthersProposals(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	mine, other := s.chatter(llm), s.chatter(llm)
	_, card := mine.propose(llm, "propose_create_expense", `{"name":"Coffee","amount":"65"}`)

	other.resolve(card.ID, "confirm", "", 404)
	other.resolve(card.ID, "cancel", "", 404)
	other.resolve("nope", "confirm", "", 404)
	other.resolve(card.ID, "confirm", `{"after":{"name":"x","amount":"1","date":"2026-03-02"}}`, 404)
	mine.resolve(card.ID, "confirm", "", 200)
}

func (s *server) listLabelNames(path, bearer string) []string {
	s.t.Helper()
	names, _, _ := s.listLabels(path, bearer, "")
	return names
}

// The Category and the Expense are written together or not at all.
func TestARefusedProposalCreatesNoCategory(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	cash := s.newLabel("/payment-methods", u.token, "Cash")

	_, card := u.propose(llm, "propose_create_expense", `{"name":"Tea","amount":"20","category":"Drinks","paymentMethod":"Cash"}`)
	u.expect("DELETE", "/payment-methods/"+cash.ID, "", 200)
	u.resolve(card.ID, "confirm", "", 422)

	if got := s.listLabelNames("/categories", u.token); len(got) != 0 {
		t.Errorf("categories = %v", got)
	}
}
