//go:build integration

package http_test

import (
	"strings"
	"testing"
	"time"
)

const secondConfirmation = `{"secondConfirmation":true}`

// ids writes the argument of a delete tool.
func ids(field string, values ...string) string {
	return `{"` + field + `":["` + strings.Join(values, `","`) + `"]}`
}

func TestAProposedDeleteNeedsASecondConfirmation(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	coffee := s.newExpense(u.token, map[string]any{"name": "Coffee", "amount": "65", "date": "2026-03-01"})
	rice := s.newExpense(u.token, map[string]any{"name": "Rice", "amount": "50", "date": "2026-03-02"})

	conversation, card := u.propose(llm, "propose_delete_expense", ids("ids", coffee.ID, rice.ID))
	if card.Entity != "expense" || card.Action != "delete" || card.Status != "pending" || !card.RequiresSecondConfirmation ||
		card.After != nil || len(card.Targets) != 2 || card.Targets[0].ID != coffee.ID ||
		card.Targets[0].Before["name"] != "Coffee" || card.Targets[0].Before["amount"] != "65.00" || card.Targets[1].ID != rice.ID {
		t.Fatalf("card = %+v", card)
	}

	for _, body := range []string{"", `{}`, `{"secondConfirmation":false}`} {
		_, res := u.resolve(card.ID, "confirm", body, 422)
		if res.Code != "BUSINESS_RULE_VIOLATION" {
			t.Errorf("code = %s", res.raw)
		}
	}
	// A delete has nothing to edit.
	u.resolve(card.ID, "confirm", `{"secondConfirmation":true,"after":{"name":"Tea","amount":"1","date":"2026-03-01"}}`, 400)
	if got := u.card(conversation); got.Status != "pending" || len(u.expenses()) != 2 {
		t.Fatalf("card = %+v", got)
	}

	confirmed, _ := u.resolve(card.ID, "confirm", secondConfirmation, 200)
	if confirmed.Status != "confirmed" || len(confirmed.Targets) != 2 {
		t.Errorf("confirmed = %+v", confirmed)
	}
	if got := u.expenses(); len(got) != 0 {
		t.Errorf("expenses = %+v", got)
	}
	if reloaded := u.card(conversation); reloaded.Status != "confirmed" || len(reloaded.Targets) != 2 {
		t.Errorf("reloaded = %+v", reloaded)
	}
	u.resolve(card.ID, "confirm", secondConfirmation, 409)
}

func TestACancelledDeleteKeepsTheRecords(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	coffee := s.newExpense(u.token, map[string]any{"name": "Coffee", "amount": "65", "date": "2026-03-01"})

	_, card := u.propose(llm, "propose_delete_expense", ids("ids", coffee.ID))
	if cancelled, _ := u.resolve(card.ID, "cancel", "", 200); cancelled.Status != "cancelled" {
		t.Errorf("cancelled = %+v", cancelled)
	}
	u.resolve(card.ID, "confirm", secondConfirmation, 409)
	if got := u.expenses(); len(got) != 1 {
		t.Errorf("expenses = %+v", got)
	}
}

// Fixed Costs and Incomes are soft deleted: past Months keep them.
func TestAConfirmedFixedCostDeleteKeepsThePast(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	rent := u.newFixedCost("Rent", "5000")
	u.moveTo(time.April)

	_, card := u.propose(llm, "propose_delete_fixed_cost", ids("ids", rent.ID))
	if card.Entity != "fixedCost" || card.Targets[0].Before["name"] != "Rent" || card.Targets[0].Before["amount"] != "5000.00" {
		t.Fatalf("card = %+v", card)
	}
	u.resolve(card.ID, "confirm", secondConfirmation, 200)

	if got := u.listedFixedCosts(); len(got) != 0 {
		t.Errorf("fixed costs = %+v", got)
	}
	for month, want := range map[string]string{"2026-03": "5000.00", "2026-04": "5000.00", "2026-05": "0.00"} {
		if got := u.summary(month).FixedCost; got != want {
			t.Errorf("%s = %s, want %s", month, got, want)
		}
	}
}

func TestAConfirmedIncomeDeleteKeepsThePast(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	salary := u.newIncome("Salary", "30000")
	u.moveTo(time.April)

	_, card := u.propose(llm, "propose_delete_income", ids("ids", salary.ID))
	if card.Entity != "income" || card.Targets[0].Before["amount"] != "30000.00" {
		t.Fatalf("card = %+v", card)
	}
	u.resolve(card.ID, "confirm", secondConfirmation, 200)

	if got := u.listedIncomes(); len(got) != 0 {
		t.Errorf("incomes = %+v", got)
	}
	if march, april := u.summary("2026-03").Income, u.summary("2026-04").Income; march != "30000.00" || april != "0.00" {
		t.Errorf("March = %s, April = %s", march, april)
	}
}

func TestAConfirmedLabelDeleteKeepsTheExpenses(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	food := s.newLabel("/categories", u.token, "Food")
	cash := s.newLabel("/payment-methods", u.token, "Cash")
	s.newExpense(u.token, map[string]any{
		"name": "Coffee", "amount": "65", "date": "2026-03-01", "categoryId": food.ID, "paymentMethodId": cash.ID,
	})

	_, category := u.propose(llm, "propose_delete_category", ids("names", "food"))
	if category.Entity != "category" || category.Targets[0].ID != food.ID || category.Targets[0].Before["name"] != "Food" {
		t.Fatalf("card = %+v", category)
	}
	_, method := u.propose(llm, "propose_delete_payment_method", ids("names", "Cash"))
	if method.Entity != "paymentMethod" || method.Targets[0].ID != cash.ID {
		t.Fatalf("card = %+v", method)
	}
	u.resolve(category.ID, "confirm", secondConfirmation, 200)
	u.resolve(method.ID, "confirm", secondConfirmation, 200)

	if categories, methods := s.listLabelNames("/categories", u.token), s.listLabelNames("/payment-methods", u.token); len(categories)+len(methods) != 0 {
		t.Errorf("categories = %v, methods = %v", categories, methods)
	}
	if got := u.expenses(); len(got) != 1 || got[0].Category != nil || got[0].PaymentMethod != nil {
		t.Errorf("expenses = %+v", got)
	}
}

func TestAConfirmedOccurrenceDeleteClearsItsRecord(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	power := u.newFixedCost("Electricity", "900")
	u.setOccurrence(power.ID, time.March, `{"actualAmount":"1020.50","paid":true}`)

	_, card := u.propose(llm, "propose_delete_occurrence", ids("fixedCostIds", power.ID))
	before := card.Targets[0].Before
	if card.Entity != "occurrence" || card.Targets[0].ID != power.ID+":2026-03" || before["name"] != "Electricity" ||
		before["actualAmount"] != "1020.50" || before["paid"] != true {
		t.Fatalf("card = %+v", card)
	}
	u.resolve(card.ID, "confirm", secondConfirmation, 200)

	got := u.occurrences(time.March)
	if len(got) != 1 || got[0].ActualAmount != nil || got[0].Paid || got[0].EffectiveAmount != "900.00" {
		t.Errorf("occurrences = %+v", got)
	}
}

// When one of the records is gone, none of them is deleted.
func TestAStaleDeleteStaysPendingAndDeletesNothing(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	coffee := s.newExpense(u.token, map[string]any{"name": "Coffee", "amount": "65", "date": "2026-03-01"})
	rice := s.newExpense(u.token, map[string]any{"name": "Rice", "amount": "50", "date": "2026-03-02"})

	conversation, card := u.propose(llm, "propose_delete_expense", ids("ids", coffee.ID, rice.ID))
	u.expect("DELETE", "/expenses/"+rice.ID, "", 200)

	_, res := u.resolve(card.ID, "confirm", secondConfirmation, 422)
	if res.Code != "BUSINESS_RULE_VIOLATION" || len(u.expenses()) != 1 || u.card(conversation).Status != "pending" {
		t.Errorf("response = %s, expenses = %+v", res.raw, u.expenses())
	}
}

// Clearing would wipe a record the card does not show.
func TestAnOccurrenceDeleteIsStaleOnceItsRecordChanged(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	power := u.newFixedCost("Electricity", "900")
	u.setOccurrence(power.ID, time.March, `{"actualAmount":"1020.50"}`)

	conversation, card := u.propose(llm, "propose_delete_occurrence", ids("fixedCostIds", power.ID))
	u.setOccurrence(power.ID, time.March, `{"actualAmount":"1100"}`)

	_, res := u.resolve(card.ID, "confirm", secondConfirmation, 422)
	got := u.occurrences(time.March)
	if res.Code != "BUSINESS_RULE_VIOLATION" || u.card(conversation).Status != "pending" ||
		got[0].ActualAmount == nil || *got[0].ActualAmount != "1100.00" {
		t.Errorf("response = %s, occurrences = %+v", res.raw, got)
	}
}

// What cannot be deleted makes no card; the model is told why.
func TestADeleteThatCannotBeProposedShowsNoCard(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	other := s.chatter(llm)
	theirs := s.newExpense(other.token, map[string]any{"name": "Coffee", "amount": "65", "date": "2026-03-01"})
	rent := u.newFixedCost("Rent", "5000")

	tooMany := make([]string, 21)
	for i := range tooMany {
		tooMany[i] = theirs.ID
	}
	for tool, arguments := range map[string]string{
		"propose_delete_expense":    ids("ids", theirs.ID),
		"propose_delete_fixed_cost": `{"ids":[]}`,
		"propose_delete_income":     ids("ids", tooMany...),
		"propose_delete_category":   ids("names", "Nothing"),
		// Nothing is recorded for it.
		"propose_delete_occurrence": ids("fixedCostIds", rent.ID),
	} {
		llm.next(useTool(tool, arguments), say("Sorry"))
		for _, event := range u.ask(u.newConversation().ID, "delete") {
			if event.Type == "proposal" {
				t.Errorf("%s showed %+v", tool, event.Proposal)
			}
		}
	}
}
