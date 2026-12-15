//go:build integration

package http_test

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

type occurrenceDTO struct {
	FixedCostID       string `json:"fixedCostId"`
	Name              string `json:"name"`
	Month             string `json:"month"`
	Amount            string `json:"amount"`
	Recorded          bool   `json:"recorded"`
	ExpenseID         string `json:"expenseId"`
	Paid              bool   `json:"paid"`
	InstallmentNumber *int   `json:"installmentNumber"`
	InstallmentCount  *int   `json:"installmentCount"`
}

type recordedDTO struct {
	expenseDTO
	Occurrence *struct {
		FixedCostID string `json:"fixedCostId"`
		Month       string `json:"month"`
	} `json:"occurrence"`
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

// tryRecord sends a recording of the Occurrences of month with items, dated the 5th of it.
func (u *member) tryRecord(month time.Month, items string, recorded *[]recordedDTO) reply {
	u.s.t.Helper()
	body := `{"month":"` + monthOf2026(month) + `","date":"2026-` + monthOf2026(month)[5:] + `-05","items":[` + items + `]}`
	return u.send("POST", "/expenses/from-occurrences", body, recorded)
}

// record records the Occurrences of month of the Fixed Costs ids, paid, and returns the Expenses.
func (u *member) record(month time.Month, ids ...string) []recordedDTO {
	u.s.t.Helper()
	items := make([]string, len(ids))
	for i, id := range ids {
		items[i] = `{"fixedCostId":"` + id + `"}`
	}
	var created []recordedDTO
	if res := u.tryRecord(month, strings.Join(items, ","), &created); res.status != 201 {
		u.s.t.Fatalf("record %s: %d %s", monthOf2026(month), res.status, res.raw)
	}
	return created
}

// Scenario 1 of the domain model.
func TestAnUnrecordedMonthUsesNoInstallment(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	loan := u.newLoan(10)
	u.record(time.January, loan.ID)

	u.moveTo(time.February)
	got := u.occurrences(time.February)
	if len(got) != 1 || got[0].Recorded || got[0].Paid || got[0].InstallmentCount == nil || *got[0].InstallmentCount != 10 ||
		got[0].InstallmentNumber == nil || *got[0].InstallmentNumber != 2 {
		t.Fatalf("February = %+v", got)
	}
	listed := u.changeFixedCost("GET", "/fixed-costs/"+loan.ID, "")
	if listed.InstallmentsPaid != 1 || *listed.InstallmentsRemaining != 9 {
		t.Errorf("fixed cost = %+v", listed)
	}
}

// Scenario 2 of the domain model: the end follows what is paid, so marking unpaid or deleting brings it back.
func TestThePaidInstallmentCountEndsAFixedCost(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	loan := u.newLoan(10)
	var october recordedDTO
	for m := time.January; m <= time.October; m++ {
		if got := u.record(m, loan.ID); m == time.October {
			october = got[0]
		}
	}

	if got := u.occurrences(time.November); len(got) != 0 {
		t.Errorf("November = %+v", got)
	}
	if res := u.tryRecord(time.November, `{"fixedCostId":"`+loan.ID+`"}`, nil); res.status != 422 || res.Code != "BUSINESS_RULE_VIOLATION" {
		t.Errorf("record past the end: %d %s", res.status, res.raw)
	}

	// Scenario 12: unpaid stays recorded and no longer counts.
	unpaid := map[string]any{"name": "Loan", "amount": "400", "date": october.Date, "paid": false}
	res, got := s.writeExpense("PUT", "/expenses/"+october.ID, u.token, unpaid)
	if res.status != 200 {
		t.Fatalf("mark unpaid: %d %s", res.status, res.raw)
	}
	if got.ID != october.ID {
		t.Errorf("updated %+v", got)
	}
	if listed := u.occurrences(time.October); len(listed) != 1 || !listed[0].Recorded || listed[0].Paid || listed[0].ExpenseID != october.ID {
		t.Errorf("October = %+v", listed)
	}
	if listed := u.occurrences(time.November); len(listed) != 1 {
		t.Errorf("November after marking unpaid = %+v", listed)
	}

	// Paid again closes it; deleting the Expense brings it back and leaves October unrecorded.
	unpaid["paid"] = true
	s.writeExpense("PUT", "/expenses/"+october.ID, u.token, unpaid)
	if listed := u.occurrences(time.November); len(listed) != 0 {
		t.Errorf("November after paying again = %+v", listed)
	}
	if res := u.send("DELETE", "/expenses/"+october.ID, "", nil); res.status != 200 {
		t.Fatalf("delete: %d %s", res.status, res.raw)
	}
	if listed := u.occurrences(time.October); len(listed) != 1 || listed[0].Recorded || listed[0].Paid || listed[0].ExpenseID != "" {
		t.Errorf("October after delete = %+v", listed)
	}
	if listed := u.occurrences(time.November); len(listed) != 1 {
		t.Errorf("November after delete = %+v", listed)
	}
}

// Scenario 3 of the domain model.
func TestPayingAheadEndsAFixedCostEarlier(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	loan := u.newLoan(4)
	for _, m := range []time.Month{time.January, time.February, time.March, time.April} {
		u.record(m, loan.ID)
	}
	if got := u.occurrences(time.May); len(got) != 0 {
		t.Errorf("May = %+v", got)
	}
}

// Scenario 11 of the domain model, and the defaults of recording.
func TestAnOccurrenceBecomesAnExpenseOfItsOwnDate(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	food := s.newLabel("/categories", u.token, "Food")
	card := s.newLabel("/payment-methods", u.token, "Card")
	var internet, rent fixedCostDTO
	if res := u.send("POST", "/fixed-costs", `{"name":"Internet","amount":"599","categoryId":"`+food.ID+`","paymentMethodId":"`+card.ID+`"}`, &internet); res.status != 201 {
		t.Fatalf("create: %d %s", res.status, res.raw)
	}
	rent = u.newFixedCost("Rent", "5000")

	var created []recordedDTO
	res := u.send("POST", "/expenses/from-occurrences", `{"month":"2026-01","date":"2025-12-30","items":[
		{"fixedCostId":"`+internet.ID+`"},{"fixedCostId":"`+rent.ID+`","amount":"4800.50","paid":false,"note":" late "}]}`, &created)
	if res.status != 201 || res.Code != "CREATED" || len(created) != 2 {
		t.Fatalf("record: %d %s", res.status, res.raw)
	}
	first, second := created[0], created[1]
	if first.Name != "Internet" || first.Amount != "599.00" || first.Date != "2025-12-30" || !first.Paid ||
		first.Category == nil || *first.Category != food || first.PaymentMethod == nil || *first.PaymentMethod != card ||
		first.Occurrence == nil || first.Occurrence.FixedCostID != internet.ID || first.Occurrence.Month != "2026-01" {
		t.Errorf("first = %+v", first)
	}
	if second.Name != "Rent" || second.Amount != "4800.50" || second.Paid || second.Note != "late" || second.Category != nil {
		t.Errorf("second = %+v", second)
	}

	// It counts in the Month of its date, and January's Occurrences are no longer open.
	if got := u.summary("2025-12"); got.Expense != "5399.50" || got.Leftover != "-5399.50" || got.FixedCostUnrecorded != "0.00" {
		t.Errorf("December = %+v", got)
	}
	// Recorded, January's Occurrences are no longer unrecorded and never entered its Leftover.
	if got := u.summary("2026-01"); got.FixedCostUnrecorded != "0.00" || got.Expense != "0.00" || got.Leftover != "0.00" {
		t.Errorf("January = %+v", got)
	}
	listed := u.occurrences(time.January)
	if len(listed) != 2 || !listed[0].Recorded || listed[0].ExpenseID != first.ID || !listed[0].Paid ||
		!listed[1].Recorded || listed[1].Paid || listed[1].ExpenseID != second.ID {
		t.Errorf("January = %+v", listed)
	}

	// Editing keeps the link; the link cannot be set or changed from the input.
	res, edited := s.writeExpense("PUT", "/expenses/"+second.ID, u.token,
		map[string]any{"name": "Flat", "amount": "4000", "date": "2026-01-20", "paid": true})
	if res.status != 200 {
		t.Fatalf("edit: %d %s", res.status, res.raw)
	}
	var got recordedDTO
	if res := u.send("GET", "/expenses/"+edited.ID, "", &got); res.status != 200 || got.Occurrence == nil || got.Occurrence.FixedCostID != rent.ID ||
		got.Occurrence.Month != "2026-01" || got.Name != "Flat" {
		t.Errorf("after edit: %d %s", res.status, res.raw)
	}
	for _, field := range []string{`"occurrence":{"fixedCostId":"` + rent.ID + `","month":"2026-02"}`, `"occurrence":null`} {
		body := `{"name":"x","amount":"1","date":"2026-01-20",` + field + `}`
		if res := u.send("POST", "/expenses", body, nil); res.status != 400 {
			t.Errorf("create with %s: %d %s", field, res.status, res.raw)
		}
		if res := u.send("PUT", "/expenses/"+second.ID, body, nil); res.status != 400 {
			t.Errorf("update with %s: %d %s", field, res.status, res.raw)
		}
	}
	// An Expense that records nothing shows no link.
	plain := s.newExpense(u.token, map[string]any{"name": "Tea", "amount": "5", "date": "2026-01-02"})
	if res := u.send("GET", "/expenses/"+plain.ID, "", nil); strings.Contains(res.raw, "occurrence") {
		t.Errorf("plain expense: %s", res.raw)
	}
}

// Scenario 13 of the domain model.
func TestARecordedExpenseKeepsItsLinkWhenItsCategoryIsDeleted(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	food := s.newLabel("/categories", u.token, "Food")
	var internet fixedCostDTO
	u.send("POST", "/fixed-costs", `{"name":"Internet","amount":"599","categoryId":"`+food.ID+`"}`, &internet)
	recorded := u.record(time.January, internet.ID)[0]

	if res := u.send("DELETE", "/categories/"+food.ID, "", nil); res.status != 200 {
		t.Fatalf("delete category: %d %s", res.status, res.raw)
	}
	var got recordedDTO
	u.send("GET", "/expenses/"+recorded.ID, "", &got)
	if got.Category != nil || got.Occurrence == nil || got.Occurrence.FixedCostID != internet.ID {
		t.Errorf("expense = %+v", got)
	}
	if fixed := u.changeFixedCost("GET", "/fixed-costs/"+internet.ID, ""); fixed.Category != nil {
		t.Errorf("fixed cost = %+v", fixed)
	}
}

func TestRecordingFailsAsAWholeAndSaysWhy(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.March)
	good, other := u.newFixedCost("Good", "10"), u.newFixedCost("Other", "20")
	stranger := s.newUserIn(time.March).newFixedCost("Theirs", "30")
	u.moveTo(time.March)
	done := u.record(time.March, other.ID)[0]
	const unknown = "00000000-0000-0000-0000-000000000000"

	for _, c := range []struct {
		name, items string
		month       time.Month
		status      int
		code        string
	}{
		{"another User's", `{"fixedCostId":"` + good.ID + `"},{"fixedCostId":"` + stranger.ID + `"}`, time.March, 404, "NOT_FOUND"},
		{"unknown", `{"fixedCostId":"` + unknown + `"}`, time.March, 404, "NOT_FOUND"},
		{"no Occurrence in the Month", `{"fixedCostId":"` + good.ID + `"}`, time.February, 422, "BUSINESS_RULE_VIOLATION"},
		{"already recorded", `{"fixedCostId":"` + good.ID + `"},{"fixedCostId":"` + other.ID + `"}`, time.March, 409, "CONFLICT"},
	} {
		res := u.tryRecord(c.month, c.items, nil)
		if res.status != c.status || res.Code != c.code {
			t.Errorf("%s: %d %s", c.name, res.status, res.raw)
		}
	}
	// Nothing was created by the batches above, other than the one recorded before.
	if got := u.expenses(); len(got) != 1 || got[0].ID != done.ID {
		t.Errorf("expenses = %+v", got)
	}
	if got := u.occurrences(time.March); len(got) != 2 || got[0].Recorded {
		t.Errorf("March = %+v", got)
	}
}

// Scenario 14 of the domain model, and the fields of the body.
func TestRecordingIsValidated(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.March)
	one := u.newFixedCost("One", "10")
	id := `"fixedCostId":"` + one.ID + `"`
	many := strings.Repeat(`{`+id+`},`, 51)

	for _, c := range []struct{ body, field string }{
		{`{"date":"2026-03-05","items":[{` + id + `}]}`, "month"},
		{`{"month":"2026-13","date":"2026-03-05","items":[{` + id + `}]}`, "month"},
		{`{"month":"2026-03","items":[{` + id + `}]}`, "date"},
		{`{"month":"2026-03","date":"05/03/2026","items":[{` + id + `}]}`, "date"},
		{`{"month":"2026-03","date":"2026-03-05","items":[]}`, "items"},
		{`{"month":"2026-03","date":"2026-03-05"}`, "items"},
		{`{"month":"2026-03","date":"2026-03-05","items":[` + many[:len(many)-1] + `]}`, "items"},
		{`{"month":"2026-03","date":"2026-03-05","items":[{}]}`, "items[0].fixedCostId"},
		{`{"month":"2026-03","date":"2026-03-05","items":[{"fixedCostId":"x"}]}`, "items[0].fixedCostId"},
		{`{"month":"2026-03","date":"2026-03-05","items":[{` + id + `},{` + id + `}]}`, "items[1].fixedCostId"},
		{`{"month":"2026-03","date":"2026-03-05","items":[{` + id + `,"amount":"0"}]}`, "items[0].amount"},
		{`{"month":"2026-03","date":"2026-03-05","items":[{` + id + `,"amount":"1.234"}]}`, "items[0].amount"},
		{`{"month":"2026-03","date":"2026-03-05","items":[{` + id + `,"note":"` + strings.Repeat("x", 501) + `"}]}`, "items[0].note"},
	} {
		res := u.send("POST", "/expenses/from-occurrences", c.body, nil)
		if res.status != 400 || res.Code != "VALIDATION_ERROR" || len(res.Errors) == 0 || res.Errors[0].Field != c.field || res.Errors[0].Message == "" {
			t.Errorf("%.80s: %d %s", c.body, res.status, res.raw)
		}
	}
	for _, body := range []string{
		`{"month":"2026-03","date":"2026-03-05","items":[{` + id + `,"occurrence":1}]}`,
		`{"month":"2026-03","date":"2026-03-05","items":[{` + id + `}],"userId":"x"}`,
		`{"month":"2026-03","date":"2026-03-05","items":[{` + id + `,"amount":5}]}`,
		`not json`,
	} {
		if res := u.send("POST", "/expenses/from-occurrences", body, nil); res.status != 400 {
			t.Errorf("%.80s: %d %s", body, res.status, res.raw)
		}
	}
	if got := u.expenses(); len(got) != 0 {
		t.Errorf("a refused body created %+v", got)
	}
}

func TestADeletedFixedCostCanStillBeRecordedWhereItAppears(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	rent := u.newFixedCost("Rent", "100")
	u.moveTo(time.March)
	u.send("DELETE", "/fixed-costs/"+rent.ID, "", nil)

	if got := u.occurrences(time.February); len(got) != 1 || got[0].Name != "Rent" {
		t.Fatalf("February = %+v", got)
	}
	u.record(time.February, rent.ID)
	if res := u.tryRecord(time.April, `{"fixedCostId":"`+rent.ID+`"}`, nil); res.status != 422 {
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
	// The shape: amount only, with no estimate, actual amount or installment tallies.
	if res := u.send("GET", "/months/2026-03/occurrences", "", nil); strings.Contains(res.raw, "estimatedAmount") ||
		strings.Contains(res.raw, "actualAmount") || strings.Contains(res.raw, "expenseId") || strings.Contains(res.raw, "installment") ||
		!strings.Contains(res.raw, `"amount":"1.00"`) || !strings.Contains(res.raw, `"recorded":false`) {
		t.Errorf("shape: %s", res.raw)
	}
	for _, c := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", "/months/2026-13/occurrences", "", 400},
		{"GET", "/months/2026-03/occurrences?pageSize=101", "", 400},
		// Gone with the OccurrenceRecord.
		{"PATCH", "/fixed-costs/" + first.ID + "/occurrences/2026-03", `{"paid":true}`, 404},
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
	for _, id := range []string{mine.ID, "00000000-0000-0000-0000-000000000000"} {
		res := intruder.tryRecord(time.January, `{"fixedCostId":"`+id+`"}`, nil)
		if res.status != 404 || res.Code != "NOT_FOUND" {
			t.Errorf("record %s: %d %s", id, res.status, res.raw)
		}
	}
	owner.moveTo(time.January)
	if got := owner.occurrences(time.January); len(got) != 1 || got[0].Recorded {
		t.Errorf("the owner now has %+v", got)
	}
	for _, c := range []call{
		{method: "GET", path: "/months/2026-01/occurrences"},
		{method: "POST", path: "/expenses/from-occurrences", body: `{"month":"2026-01","date":"2026-01-05","items":[{"fixedCostId":"` + mine.ID + `"}]}`},
	} {
		if res := s.do(c); res.status != 401 {
			t.Errorf("%s %s without a token: %d %s", c.method, c.path, res.status, res.raw)
		}
	}
}
