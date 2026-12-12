//go:build integration

package http_test

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

type occurrenceDTO struct {
	FixedCostID           string  `json:"fixedCostId"`
	Name                  string  `json:"name"`
	Month                 string  `json:"month"`
	EstimatedAmount       string  `json:"estimatedAmount"`
	ActualAmount          *string `json:"actualAmount"`
	EffectiveAmount       string  `json:"effectiveAmount"`
	Paid                  bool    `json:"paid"`
	InstallmentNumber     *int    `json:"installmentNumber"`
	InstallmentCount      *int    `json:"installmentCount"`
	InstallmentsPaid      int     `json:"installmentsPaid"`
	InstallmentsRemaining *int    `json:"installmentsRemaining"`
}

func monthOf2026(month time.Month) string {
	return time.Date(2026, month, 1, 0, 0, 0, 0, time.UTC).Format("2006-01")
}

func (u *member) newLoan(count int) fixedCostDTO {
	u.s.t.Helper()
	var loan fixedCostDTO
	res := u.send("POST", "/fixed-costs", `{"name":"Loan","amount":"400","installmentCount":`+strconv.Itoa(count)+`}`, &loan)
	if res.status != 201 {
		u.s.t.Fatalf("create loan: %d %s", res.status, res.raw)
	}
	return loan
}

func (u *member) occurrences(month time.Month) []occurrenceDTO {
	u.s.t.Helper()
	var listed []occurrenceDTO
	if res := u.send("GET", "/months/"+monthOf2026(month)+"/occurrences", "", &listed); res.status != 200 {
		u.s.t.Fatalf("occurrences: %d %s", res.status, res.raw)
	}
	return listed
}

func (u *member) setOccurrence(id string, month time.Month, body string) occurrenceDTO {
	u.s.t.Helper()
	var changed occurrenceDTO
	res := u.send("PATCH", "/fixed-costs/"+id+"/occurrences/"+monthOf2026(month), body, &changed)
	if res.status != 200 {
		u.s.t.Fatalf("patch %s of %s: %d %s", body, monthOf2026(month), res.status, res.raw)
	}
	return changed
}

// Scenario 1 of the domain model.
func TestAnUnpaidMonthUsesNoInstallment(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	loan := u.newLoan(10)
	u.setOccurrence(loan.ID, time.January, `{"paid":true}`)

	u.moveTo(time.February)
	got := u.occurrences(time.February)
	if len(got) != 1 || got[0].Paid || got[0].InstallmentsPaid != 1 || got[0].InstallmentsRemaining == nil ||
		*got[0].InstallmentsRemaining != 9 || got[0].InstallmentNumber == nil || *got[0].InstallmentNumber != 2 {
		t.Fatalf("February = %+v", got)
	}
	if total := u.summary("2026-02").FixedCost; total != "400.00" {
		t.Errorf("February total = %s", total)
	}
	listed := u.changeFixedCost("GET", "/fixed-costs/"+loan.ID, "")
	if listed.InstallmentsPaid != 1 || *listed.InstallmentsRemaining != 9 {
		t.Errorf("fixed cost = %+v", listed)
	}
}

// Scenario 2 of the domain model, and unticking.
func TestThePaidInstallmentCountEndsAFixedCost(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	loan := u.newLoan(10)
	for m := time.January; m <= time.October; m++ {
		u.setOccurrence(loan.ID, m, `{"paid":true}`)
	}

	if got := u.occurrences(time.November); len(got) != 0 {
		t.Errorf("November = %+v", got)
	}
	if got, want := u.fixedCosts(12), strings.Repeat("400.00 ", 10)+"0.00 0.00"; got != want {
		t.Errorf("totals = %s", got)
	}
	path := "/fixed-costs/" + loan.ID + "/occurrences/2026-11"
	res := u.send("PATCH", path, `{"paid":true}`, nil)
	if res.status != 422 || res.Code != "BUSINESS_RULE_VIOLATION" {
		t.Errorf("tick past the end: %d %s", res.status, res.raw)
	}

	if got := u.setOccurrence(loan.ID, time.October, `{"paid":false}`); got.Paid || got.InstallmentsPaid != 9 {
		t.Errorf("untick: %+v", got)
	}
	if got := u.occurrences(time.November); len(got) != 1 {
		t.Errorf("November after unticking = %+v", got)
	}
	if total := u.summary("2026-11").FixedCost; total != "400.00" {
		t.Errorf("November total = %s", total)
	}
}

// Scenario 3 of the domain model.
func TestPayingAheadEndsAFixedCostEarlier(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	loan := u.newLoan(4)
	u.setOccurrence(loan.ID, time.January, `{"paid":true}`)
	for _, m := range []time.Month{time.February, time.March, time.April} {
		u.setOccurrence(loan.ID, m, `{"paid":true}`)
	}
	if got, want := u.fixedCosts(5), "400.00 400.00 400.00 400.00 0.00"; got != want {
		t.Errorf("totals = %s, want %s", got, want)
	}
}

func TestAnActualAmountReplacesTheEstimateForItsMonthOnly(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	electricity := u.newFixedCost("Electricity", "1000")

	got := u.setOccurrence(electricity.ID, time.January, `{"actualAmount":"1234.50"}`)
	if got.EstimatedAmount != "1000.00" || got.ActualAmount == nil || *got.ActualAmount != "1234.50" ||
		got.EffectiveAmount != "1234.50" || got.Paid || got.Month != "2026-01" || got.Name != "Electricity" {
		t.Errorf("set: %+v", got)
	}
	if got, want := u.fixedCosts(2), "1234.50 1000.00"; got != want {
		t.Errorf("totals = %s, want %s", got, want)
	}

	// Paid Status changes no total, and leaves the actual amount.
	if got := u.setOccurrence(electricity.ID, time.January, `{"paid":true}`); got.EffectiveAmount != "1234.50" || !got.Paid {
		t.Errorf("paid: %+v", got)
	}
	if got, want := u.fixedCosts(2), "1234.50 1000.00"; got != want {
		t.Errorf("totals when paid = %s", got)
	}

	// Without an end there is no installment to count.
	res := u.send("GET", "/months/2026-01/occurrences", "", nil)
	if strings.Contains(res.raw, "installmentNumber") || strings.Contains(res.raw, "installmentsRemaining") ||
		!strings.Contains(res.raw, `"installmentsPaid":1`) {
		t.Errorf("no end: %s", res.raw)
	}

	if got := u.setOccurrence(electricity.ID, time.January, `{"actualAmount":null}`); got.ActualAmount != nil || got.EffectiveAmount != "1000.00" || !got.Paid {
		t.Errorf("cleared: %+v", got)
	}
}

func TestADeletedFixedCostCanStillBeTicked(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	rent := u.newFixedCost("Rent", "100")
	u.moveTo(time.March)
	u.send("DELETE", "/fixed-costs/"+rent.ID, "", nil)

	if got := u.occurrences(time.February); len(got) != 1 || got[0].Name != "Rent" {
		t.Fatalf("February = %+v", got)
	}
	u.setOccurrence(rent.ID, time.February, `{"paid":true}`)
	if res := u.send("PATCH", "/fixed-costs/"+rent.ID+"/occurrences/2026-04", `{"paid":true}`, nil); res.status != 422 {
		t.Errorf("after it ended: %d %s", res.status, res.raw)
	}
}

func TestOccurrencesArePagedAndValidated(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.March)
	first := u.newFixedCost("A", "1")
	u.newFixedCost("B", "2")

	var page []occurrenceDTO
	res := u.send("GET", "/months/2026-03/occurrences?page=2&pageSize=1", "", &page)
	if res.status != 200 || len(page) != 1 || page[0].Name != "B" || !strings.Contains(res.raw, `"totalItems":2`) {
		t.Errorf("page 2: %d %s", res.status, res.raw)
	}
	path := "/fixed-costs/" + first.ID + "/occurrences/"
	for _, c := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", "/months/2026-13/occurrences", "", 400},
		{"GET", "/months/2026-03/occurrences?pageSize=101", "", 400},
		{"PATCH", path + "2026-13", `{"paid":true}`, 400},
		{"PATCH", path + "2026-03", `{}`, 400},
		{"PATCH", path + "2026-03", `{"actualAmount":"0"}`, 400},
		{"PATCH", path + "2026-03", `{"actualAmount":5}`, 400},
		{"PATCH", path + "2026-03", `{"paid":true,"amount":"1"}`, 400},
		{"PATCH", path + "2026-02", `{"paid":true}`, 422},
	} {
		if res := u.send(c.method, c.path, c.body, nil); res.status != c.status {
			t.Errorf("%s %s %s: %d %s", c.method, c.path, c.body, res.status, res.raw)
		}
	}
}

func TestUsersCannotReachEachOthersOccurrences(t *testing.T) {
	s := newServer(t)
	owner := s.newUserIn(time.January)
	mine := owner.newFixedCost("Private", "500")
	intruder := s.newUserIn(time.January)

	if got := intruder.occurrences(time.January); len(got) != 0 {
		t.Errorf("the intruder sees %+v", got)
	}
	for _, id := range []string{mine.ID, "00000000-0000-0000-0000-000000000000", "not-an-id"} {
		res := intruder.send("PATCH", "/fixed-costs/"+id+"/occurrences/2026-01", `{"paid":true}`, nil)
		if res.status != 404 || res.Code != "NOT_FOUND" {
			t.Errorf("patch %s: %d %s", id, res.status, res.raw)
		}
	}
	owner.moveTo(time.January)
	if got := owner.occurrences(time.January); len(got) != 1 || got[0].Paid {
		t.Errorf("the owner now has %+v", got)
	}
	for _, c := range []call{
		{method: "GET", path: "/months/2026-01/occurrences"},
		{method: "PATCH", path: "/fixed-costs/" + mine.ID + "/occurrences/2026-01", body: `{"paid":true}`},
	} {
		if res := s.do(c); res.status != 401 {
			t.Errorf("%s %s without a token: %d %s", c.method, c.path, res.status, res.raw)
		}
	}
}
