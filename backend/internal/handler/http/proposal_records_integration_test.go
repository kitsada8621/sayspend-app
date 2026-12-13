//go:build integration

package http_test

import (
	"strings"
	"testing"
	"time"
)

// refused confirms a card that can no longer apply, and checks that it stays pending.
func (u *member) refused(conversationID, id string, status int, code string) {
	u.s.t.Helper()
	_, res := u.resolve(id, "confirm", "", status)
	if res.Code != code {
		u.s.t.Errorf("code = %s", res.raw)
	}
	if got := u.card(conversationID); got.Status != "pending" {
		u.s.t.Errorf("status = %+v", got)
	}
}

func (u *member) listedFixedCosts() []fixedCostDTO {
	u.s.t.Helper()
	var listed []fixedCostDTO
	if res := u.send("GET", "/fixed-costs", "", &listed); res.status != 200 {
		u.s.t.Fatalf("fixed costs: %d %s", res.status, res.raw)
	}
	return listed
}

func (u *member) listedIncomes() []incomeDTO {
	u.s.t.Helper()
	var listed []incomeDTO
	if res := u.send("GET", "/incomes", "", &listed); res.status != 200 {
		u.s.t.Fatalf("incomes: %d %s", res.status, res.raw)
	}
	return listed
}

func TestAProposedFixedCostIsSavedOnlyOnConfirm(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)

	conversation, card := u.propose(llm, "propose_create_fixed_cost", `{"name":"Loan","amount":"400","installmentCount":10}`)
	if card.Entity != "fixedCost" || card.Action != "create" || card.After["name"] != "Loan" ||
		card.After["amount"] != "400.00" || card.After["installmentCount"] != float64(10) {
		t.Fatalf("card = %+v", card)
	}
	if got := u.listedFixedCosts(); len(got) != 0 {
		t.Fatalf("saved before confirm: %+v", got)
	}
	u.resolve(card.ID, "confirm", "", 200)
	got := u.listedFixedCosts()
	if len(got) != 1 || got[0].Name != "Loan" || got[0].Amount != "400.00" || got[0].CreatedMonth != "2026-03" ||
		got[0].InstallmentCount == nil || *got[0].InstallmentCount != 10 {
		t.Errorf("fixed costs = %+v", got)
	}
	if reloaded := u.card(conversation); reloaded.Status != "confirmed" || reloaded.After["installmentCount"] != float64(10) {
		t.Errorf("reloaded = %+v", reloaded)
	}
}

func TestAConfirmedFixedCostAmountAppliesFromTheMonthOfConfirming(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	rent := u.newFixedCost("Rent", "5000")

	_, card := u.propose(llm, "propose_update_fixed_cost", `{"id":"`+rent.ID+`","amount":"5500"}`)
	if card.Action != "update" || len(card.Targets) != 1 || card.Targets[0].ID != rent.ID ||
		card.Targets[0].Before["amount"] != "5000.00" || card.After["amount"] != "5500.00" || card.After["name"] != "Rent" {
		t.Fatalf("card = %+v", card)
	}
	// What the User changed meanwhile is kept.
	u.expect("PATCH", "/fixed-costs/"+rent.ID, `{"name":"Condo"}`, 200)
	u.moveTo(time.April)
	confirmed, _ := u.resolve(card.ID, "confirm", "", 200)

	if march, april := u.summary("2026-03").FixedCost, u.summary("2026-04").FixedCost; march != "5000.00" || april != "5500.00" {
		t.Errorf("March = %s, April = %s", march, april)
	}
	if got := u.listedFixedCosts(); got[0].Name != "Condo" {
		t.Errorf("fixed costs = %+v", got)
	}
	if before := confirmed.Targets[0].Before; before["name"] != "Condo" || before["amount"] != "5000.00" {
		t.Errorf("before = %+v", before)
	}
}

func TestAStaleFixedCostProposalStaysPending(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	rent := u.newFixedCost("Rent", "5000")

	conversation, card := u.propose(llm, "propose_update_fixed_cost", `{"id":"`+rent.ID+`","amount":"5500"}`)
	u.expect("DELETE", "/fixed-costs/"+rent.ID, "", 200)
	u.refused(conversation, card.ID, 422, "BUSINESS_RULE_VIOLATION")
}

func TestAProposedIncomeIsSavedOnlyOnConfirm(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)

	_, card := u.propose(llm, "propose_create_income", `{"name":"Salary","amount":"30000"}`)
	if card.Entity != "income" || card.Action != "create" || card.After["amount"] != "30000.00" {
		t.Fatalf("card = %+v", card)
	}
	if got := u.listedIncomes(); len(got) != 0 {
		t.Fatalf("saved before confirm: %+v", got)
	}
	u.resolve(card.ID, "confirm", "", 200)
	got := u.listedIncomes()
	if len(got) != 1 || got[0].Name != "Salary" || got[0].Amount != "30000.00" {
		t.Fatalf("incomes = %+v", got)
	}

	// Domain scenario 4: the new amount applies from the Month of confirming.
	_, raise := u.propose(llm, "propose_update_income", `{"id":"`+got[0].ID+`","amount":"32000"}`)
	if raise.Targets[0].Before["amount"] != "30000.00" || raise.After["name"] != "Salary" {
		t.Fatalf("card = %+v", raise)
	}
	u.moveTo(time.April)
	u.resolve(raise.ID, "confirm", "", 200)
	if march, april := u.summary("2026-03").Income, u.summary("2026-04").Income; march != "30000.00" || april != "32000.00" {
		t.Errorf("March = %s, April = %s", march, april)
	}
}

func TestAStaleIncomeProposalStaysPending(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	salary := u.newIncome("Salary", "30000")

	conversation, card := u.propose(llm, "propose_update_income", `{"id":"`+salary.ID+`","name":"Pay"}`)
	u.expect("DELETE", "/incomes/"+salary.ID, "", 200)
	u.refused(conversation, card.ID, 422, "BUSINESS_RULE_VIOLATION")
}

func TestAProposedOccurrenceIsRecordedOnlyOnConfirm(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	power := u.newFixedCost("Electricity", "900")

	conversation, card := u.propose(llm, "propose_update_occurrence", `{"fixedCostId":"`+power.ID+`","actualAmount":"1020.50"}`)
	if card.Entity != "occurrence" || card.Action != "update" || len(card.Targets) != 1 ||
		card.Targets[0].ID != power.ID+":2026-03" || card.Targets[0].Before["name"] != "Electricity" ||
		card.Targets[0].Before["month"] != "2026-03" || card.Targets[0].Before["estimatedAmount"] != "900.00" ||
		card.Targets[0].Before["actualAmount"] != nil || card.After["actualAmount"] != "1020.50" || card.After["paid"] != false {
		t.Fatalf("card = %+v", card)
	}
	if got := u.occurrences(time.March); got[0].ActualAmount != nil {
		t.Fatalf("recorded before confirm: %+v", got)
	}
	// What the User ticked meanwhile is kept.
	u.setOccurrence(power.ID, time.March, `{"paid":true}`)
	u.resolve(card.ID, "confirm", "", 200)
	got := u.occurrences(time.March)
	if got[0].ActualAmount == nil || *got[0].ActualAmount != "1020.50" || !got[0].Paid {
		t.Errorf("occurrences = %+v", got)
	}
	if reloaded := u.card(conversation); reloaded.Targets[0].ID != power.ID+":2026-03" || reloaded.After["paid"] != true {
		t.Errorf("reloaded = %+v", reloaded)
	}

	// An empty actual amount goes back to the estimate, and another Month can be named.
	_, undo := u.propose(llm, "propose_update_occurrence", `{"fixedCostId":"`+power.ID+`","month":"2026-03","actualAmount":""}`)
	if undo.After["actualAmount"] != nil || undo.Targets[0].Before["actualAmount"] != "1020.50" {
		t.Fatalf("card = %+v", undo)
	}
	u.resolve(undo.ID, "confirm", "", 200)
	if got := u.occurrences(time.March); got[0].ActualAmount != nil || !got[0].Paid {
		t.Errorf("occurrences = %+v", got)
	}
}

func TestAnOccurrenceProposalWithoutAnOccurrenceStaysPending(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	gym := u.newFixedCost("Gym", "1000")

	conversation, card := u.propose(llm, "propose_update_occurrence", `{"fixedCostId":"`+gym.ID+`","month":"2026-04","paid":true}`)
	// Turned off in March, it is gone from April.
	u.expect("PUT", "/fixed-costs/"+gym.ID+"/active", `{"active":false}`, 200)
	u.refused(conversation, card.ID, 422, "BUSINESS_RULE_VIOLATION")

	// Nor can one be proposed for it.
	if got := u.toolResult(llm, "propose_update_occurrence", `{"fixedCostId":"`+gym.ID+`","month":"2026-04","paid":true}`); !strings.Contains(got, `"error"`) {
		t.Errorf("tool result = %s", got)
	}
}

func TestAProposedPaymentMethodHasAUniqueName(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)

	_, create := u.propose(llm, "propose_create_payment_method", `{"name":"Cash"}`)
	if create.Entity != "paymentMethod" || create.Action != "create" || create.After["name"] != "Cash" {
		t.Fatalf("card = %+v", create)
	}
	if got := s.listLabelNames("/payment-methods", u.token); len(got) != 0 {
		t.Fatalf("created before confirm: %v", got)
	}
	u.resolve(create.ID, "confirm", "", 200)

	_, rename := u.propose(llm, "propose_update_payment_method", `{"name":"cash","newName":"Wallet"}`)
	if rename.Action != "update" || rename.Targets[0].Before["name"] != "Cash" || rename.After["name"] != "Wallet" {
		t.Fatalf("card = %+v", rename)
	}
	u.resolve(rename.ID, "confirm", "", 200)
	if got := s.listLabelNames("/payment-methods", u.token); len(got) != 1 || got[0] != "Wallet" {
		t.Errorf("payment methods = %v", got)
	}

	// The name is taken between proposing and confirming.
	conversation, late := u.propose(llm, "propose_create_payment_method", `{"name":"Card"}`)
	s.newLabel("/payment-methods", u.token, "card")
	u.refused(conversation, late.ID, 409, "CONFLICT")
}

func TestAStalePaymentMethodProposalStaysPending(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	cash := s.newLabel("/payment-methods", u.token, "Cash")

	conversation, card := u.propose(llm, "propose_update_payment_method", `{"name":"Cash","newName":"Wallet"}`)
	u.expect("DELETE", "/payment-methods/"+cash.ID, "", 200)
	u.refused(conversation, card.ID, 422, "BUSINESS_RULE_VIOLATION")
}

func TestProposedRecordsCanBeEditedOnConfirm(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)

	_, loan := u.propose(llm, "propose_create_fixed_cost", `{"name":"Loan","amount":"400","installmentCount":10}`)
	_, res := u.resolve(loan.ID, "confirm", `{"after":{"name":"Loan","amount":"0"}}`, 400)
	if !strings.Contains(res.raw, `"after.amount"`) {
		t.Errorf("errors = %s", res.raw)
	}
	u.resolve(loan.ID, "confirm", `{"after":{"name":"Car","amount":"450","installmentCount":null}}`, 200)
	cost := u.listedFixedCosts()[0]
	if cost.Name != "Car" || cost.Amount != "450.00" || cost.InstallmentCount != nil {
		t.Errorf("fixed cost = %+v", cost)
	}

	_, pay := u.propose(llm, "propose_create_income", `{"name":"Salary","amount":"1"}`)
	u.resolve(pay.ID, "confirm", `{"after":{"name":"Bonus","amount":"2"}}`, 200)
	if got := u.listedIncomes(); got[0].Name != "Bonus" || got[0].Amount != "2.00" {
		t.Errorf("incomes = %+v", got)
	}

	_, tick := u.propose(llm, "propose_update_occurrence", `{"fixedCostId":"`+cost.ID+`","paid":true}`)
	_, res = u.resolve(tick.ID, "confirm", `{"after":{"actualAmount":"x"}}`, 400)
	if !strings.Contains(res.raw, `"after.actualAmount"`) {
		t.Errorf("errors = %s", res.raw)
	}
	u.resolve(tick.ID, "confirm", `{"after":{"actualAmount":"460","paid":true}}`, 200)
	got := u.occurrences(time.March)
	if got[0].ActualAmount == nil || *got[0].ActualAmount != "460.00" || !got[0].Paid {
		t.Errorf("occurrences = %+v", got)
	}

	_, card := u.propose(llm, "propose_create_payment_method", `{"name":"Cash"}`)
	// Only an Expense comes with a new Category.
	u.resolve(card.ID, "confirm", `{"after":{"name":"Bank"},"newCategory":{"name":"X"}}`, 400)
	u.resolve(card.ID, "confirm", `{"after":{"name":"Bank"}}`, 200)
	if got := s.listLabelNames("/payment-methods", u.token); len(got) != 1 || got[0] != "Bank" {
		t.Errorf("payment methods = %v", got)
	}
}

func TestBadRecordProposalsAreToldToTheModel(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	mine, other := s.chatter(llm), s.chatter(llm)
	theirCost := other.newFixedCost("Theirs", "9")
	theirPay := other.newIncome("Theirs", "9")
	s.newLabel("/payment-methods", other.token, "Secret card")
	cost := mine.newFixedCost("Own", "9")
	pay := mine.newIncome("Own", "9")
	s.newLabel("/payment-methods", mine.token, "Cash")

	for tool, arguments := range map[string][]string{
		"propose_create_fixed_cost": {
			`{"name":"Rent","amount":"0"}`, `{"amount":"5"}`, `{"name":"Rent","amount":"5","installmentCount":601}`,
			`{"name":"Rent","amount":"5","installmentCount":-1}`,
		},
		"propose_update_fixed_cost": {
			`{"id":"` + theirCost.ID + `","amount":"1"}`, `{"id":"nope","amount":"1"}`, `{"id":"` + cost.ID + `"}`,
		},
		"propose_create_income": {`{"name":"","amount":"5"}`, `{"name":"Pay"}`},
		"propose_update_income": {`{"id":"` + theirPay.ID + `","amount":"1"}`, `{"id":"` + pay.ID + `","name":"Own"}`},
		"propose_update_occurrence": {
			`{"fixedCostId":"` + theirCost.ID + `","paid":true}`, `{"fixedCostId":"nope","paid":true}`,
			`{"fixedCostId":"` + cost.ID + `"}`, `{"fixedCostId":"` + cost.ID + `","month":"soon","paid":true}`,
			`{"fixedCostId":"` + cost.ID + `","actualAmount":"-1"}`,
		},
		"propose_create_payment_method": {`{"name":""}`, `{"name":"CASH"}`},
		"propose_update_payment_method": {`{"name":"Secret card","newName":"Mine"}`, `{"name":"Cash","newName":"Cash"}`},
	} {
		for _, bad := range arguments {
			if got := mine.toolResult(llm, tool, bad); !strings.Contains(got, `"error"`) {
				t.Errorf("%s %s: %s", tool, bad, got)
			}
		}
	}
}
