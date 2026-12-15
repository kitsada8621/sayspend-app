//go:build integration

package http_test

import (
	"strings"
	"testing"
	"time"
)

func TestAProposedOccurrenceIsRecordedOnlyOnConfirm(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	loan := u.newLoan(3)
	month := monthOf2026(time.March)

	conversation, card := u.propose(llm, "propose_record_occurrence", `{"fixedCostId":"`+loan.ID+`","month":"`+month+`","note":"March"}`)
	items, _ := card.After["items"].([]any)
	if card.Entity != "occurrence" || card.Action != "create" || card.After["month"] != month || len(items) != 1 {
		t.Fatalf("card = %+v", card)
	}
	item := items[0].(map[string]any)
	if item["fixedCostId"] != loan.ID || item["amount"] != "400.00" || item["paid"] != true || item["note"] != "March" {
		t.Errorf("item = %+v", item)
	}
	if got := u.expenses(); len(got) != 0 {
		t.Fatalf("recorded before confirm: %+v", got)
	}

	confirmed, _ := u.resolve(card.ID, "confirm", "", 200)
	if confirmed.Status != "confirmed" {
		t.Errorf("confirmed = %+v", confirmed)
	}
	got := u.occurrences(time.March)
	if len(got) != 1 || !got[0].Recorded || !got[0].Paid || got[0].Amount != "400.00" {
		t.Errorf("occurrences = %+v", got)
	}
	if spent := u.expenses(); len(spent) != 1 || spent[0].Name != "Loan" || spent[0].Note != "March" || !spent[0].Paid {
		t.Errorf("expenses = %+v", spent)
	}
	if reloaded := u.card(conversation); reloaded.Status != "confirmed" {
		t.Errorf("reloaded = %+v", reloaded)
	}
}

func TestAProposedOccurrenceTakesTheGivenAmountDateAndPaidStatus(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	loan := u.newLoan(3)

	_, card := u.propose(llm, "propose_record_occurrence",
		`{"fixedCostId":"`+loan.ID+`","amount":"350.50","date":"2026-03-30","paid":false}`)
	item := card.After["items"].([]any)[0].(map[string]any)
	if card.After["date"] != "2026-03-30" || item["amount"] != "350.50" || item["paid"] != false {
		t.Fatalf("card = %+v", card)
	}
	u.resolve(card.ID, "confirm", "", 200)
	if spent := u.expenses(); len(spent) != 1 || spent[0].Amount != "350.50" || spent[0].Date != "2026-03-30" || spent[0].Paid {
		t.Errorf("expenses = %+v", spent)
	}
}

func TestAnOccurrenceCardRefusesWhatTheFormRefuses(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	loan := u.newLoan(3)

	// Recorded on the form after the card was shown.
	conversation, card := u.propose(llm, "propose_record_occurrence", `{"fixedCostId":"`+loan.ID+`"}`)
	u.record(time.March, loan.ID)
	u.refused(conversation, card.ID, 409, "CONFLICT")

	// The last installment was used up by another Occurrence, so this one is gone.
	last := u.newLoan(1)
	conversation, card = u.propose(llm, "propose_record_occurrence", `{"fixedCostId":"`+last.ID+`","month":"2026-04"}`)
	u.record(time.March, last.ID)
	u.refused(conversation, card.ID, 422, "BUSINESS_RULE_VIOLATION")
}

func TestAnOccurrenceCardHasNothingToEdit(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u := s.chatter(llm)
	loan := u.newLoan(3)

	conversation, card := u.propose(llm, "propose_record_occurrence", `{"fixedCostId":"`+loan.ID+`"}`)
	_, res := u.resolve(card.ID, "confirm", `{"after":{"month":"2026-03","date":"2026-03-05","items":[{"fixedCostId":"`+loan.ID+`"}]}}`, 400)
	if res.Code != "BAD_REQUEST" {
		t.Errorf("code = %s", res.raw)
	}
	if got := u.card(conversation); got.Status != "pending" {
		t.Errorf("card = %+v", got)
	}
}

func TestOnlyAnOccurrenceOfTheUserThatIsNotRecordedCanBeProposed(t *testing.T) {
	s := newServer(t)
	llm := newScriptedLLM(t)
	u, other := s.chatter(llm), s.chatter(llm)
	loan := u.newLoan(3)
	theirs := other.newFixedCost("Secret rent", "999")
	u.record(time.March, loan.ID)

	for name, arguments := range map[string]string{
		"recorded":      `{"fixedCostId":"` + loan.ID + `"}`,
		"another user":  `{"fixedCostId":"` + theirs.ID + `"}`,
		"not an id":     `{"fixedCostId":"rent"}`,
		"bad month":     `{"fixedCostId":"` + loan.ID + `","month":"soon"}`,
		"bad amount":    `{"fixedCostId":"` + loan.ID + `","month":"2026-04","amount":"0"}`,
		"bad date":      `{"fixedCostId":"` + loan.ID + `","month":"2026-04","date":"5 April"}`,
		"too long note": `{"fixedCostId":"` + loan.ID + `","month":"2026-04","note":"` + strings.Repeat("x", 501) + `"}`,
	} {
		llm.next(useTool("propose_record_occurrence", arguments), say("Sorry"))
		for _, event := range u.ask(u.newConversation().ID, "paid") {
			if event.Type == "proposal" {
				t.Errorf("%s showed %+v", name, event.Proposal)
			}
		}
	}
}
