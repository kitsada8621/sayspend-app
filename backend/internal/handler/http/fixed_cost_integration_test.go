//go:build integration

package http_test

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"
)

type fixedCostDTO struct {
	ID                    string    `json:"id"`
	Name                  string    `json:"name"`
	Amount                string    `json:"amount"`
	Active                bool      `json:"active"`
	InstallmentCount      *int      `json:"installmentCount"`
	InstallmentsPaid      int       `json:"installmentsPaid"`
	InstallmentsRemaining *int      `json:"installmentsRemaining"`
	CreatedMonth          string    `json:"createdMonth"`
	Category              *labelDTO `json:"category"`
	PaymentMethod         *labelDTO `json:"paymentMethod"`
}

func (u *member) newFixedCost(name, amount string) fixedCostDTO {
	u.s.t.Helper()
	var created fixedCostDTO
	res := u.send("POST", "/fixed-costs", `{"name":"`+name+`","amount":"`+amount+`"}`, &created)
	if res.status != 201 {
		u.s.t.Fatalf("create fixed cost: %d %s", res.status, res.raw)
	}
	return created
}

func (u *member) changeFixedCost(method, path, body string) fixedCostDTO {
	u.s.t.Helper()
	var changed fixedCostDTO
	if res := u.send(method, path, body, &changed); res.status != 200 {
		u.s.t.Fatalf("%s %s: %d %s", method, path, res.status, res.raw)
	}
	return changed
}

// fixedCosts lists the Fixed Cost of each Month of 2026, from January.
func (u *member) fixedCosts(count int) string {
	u.s.t.Helper()
	totals := make([]string, count)
	for i := range totals {
		totals[i] = u.summary(time.Date(2026, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC).Format("2006-01")).FixedCostUnrecorded
	}
	return strings.Join(totals, " ")
}

func TestUsersManageTheirFixedCosts(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.March)

	var rent fixedCostDTO
	res := u.send("POST", "/fixed-costs", `{"name":"  Rent ","amount":"5000"}`, &rent)
	if res.status != 201 || res.Code != "CREATED" || rent.Name != "Rent" || rent.Amount != "5000.00" || !rent.Active || rent.CreatedMonth != "2026-03" {
		t.Fatalf("create: %d %s", res.status, res.raw)
	}
	// With no end there is no count, and none remaining.
	assertFields(t, dataOf(t, res), "active", "amount", "createdMonth", "id", "installmentsPaid", "name")
	path := "/fixed-costs/" + rent.ID

	if got := u.changeFixedCost("PATCH", path, `{"name":"Flat","installmentCount":10}`); got.Name != "Flat" || got.Amount != "5000.00" ||
		got.InstallmentCount == nil || *got.InstallmentCount != 10 || got.InstallmentsRemaining == nil || *got.InstallmentsRemaining != 10 {
		t.Errorf("patch: %+v", got)
	}
	if got := u.changeFixedCost("PATCH", path, `{"amount":"5500"}`); got.InstallmentCount == nil || got.Amount != "5500.00" {
		t.Errorf("an absent count stays: %+v", got)
	}
	if got := u.changeFixedCost("PATCH", path, `{"installmentCount":null}`); got.InstallmentCount != nil || got.InstallmentsRemaining != nil {
		t.Errorf("a null count ends the end: %+v", got)
	}
	if got := u.changeFixedCost("GET", path, ""); got.Name != "Flat" {
		t.Errorf("get: %+v", got)
	}
	var loan fixedCostDTO
	if res := u.send("POST", "/fixed-costs", `{"name":"Loan","amount":"1.50","installmentCount":600}`, &loan); res.status != 201 ||
		loan.InstallmentCount == nil || *loan.InstallmentCount != 600 {
		t.Fatalf("create with a count: %d %s", res.status, res.raw)
	}

	// It is switched off at once, though this Month still counts it.
	if got := u.changeFixedCost("PUT", path+"/active", `{"active":false}`); got.Active {
		t.Errorf("off: %+v", got)
	}

	list := func(query string) string {
		var items []fixedCostDTO
		res := u.send("GET", "/fixed-costs"+query, "", &items)
		if res.status != 200 {
			t.Fatalf("list: %d %s", res.status, res.raw)
		}
		names := make([]string, len(items))
		for i, item := range items {
			names[i] = item.Name
		}
		return strings.Join(names, ",")
	}
	for query, want := range map[string]string{
		"": "Flat,Loan", "?active=true": "Loan", "?active=false": "Flat", "?page=2&pageSize=1": "Loan",
	} {
		if got := list(query); got != want {
			t.Errorf("list %q = %s, want %s", query, got, want)
		}
	}

	if res := u.send("DELETE", path, "", nil); res.status != 200 || res.Code != "SUCCESS" {
		t.Fatalf("delete: %d %s", res.status, res.raw)
	}
	if got := list(""); got != "Loan" {
		t.Errorf("after delete = %s", got)
	}
	for method, body := range map[string]string{"GET": "", "PATCH": `{"name":"x"}`, "DELETE": ""} {
		if res := u.send(method, path, body, nil); res.status != 404 {
			t.Errorf("%s a deleted Fixed Cost: %d %s", method, res.status, res.raw)
		}
	}
}

// Scenario 6 of the domain model.
func TestAFixedCostTurnedOffStillAppearsThatMonth(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	netflix := u.newFixedCost("Netflix", "400")
	path := "/fixed-costs/" + netflix.ID + "/active"

	u.moveTo(time.March)
	u.changeFixedCost("PUT", path, `{"active":false}`)
	if got, want := u.fixedCosts(4), "400.00 400.00 400.00 0.00"; got != want {
		t.Errorf("off: %s, want %s", got, want)
	}

	// The latest action of a Month wins.
	u.changeFixedCost("PUT", path, `{"active":true}`)
	if got, want := u.fixedCosts(4), "400.00 400.00 400.00 400.00"; got != want {
		t.Errorf("back on: %s, want %s", got, want)
	}
	u.changeFixedCost("PUT", path, `{"active":false}`)

	// Back on later, with a new amount, leaves the gap and the past alone.
	u.moveTo(time.May)
	u.changeFixedCost("PATCH", "/fixed-costs/"+netflix.ID, `{"amount":"450"}`)
	u.changeFixedCost("PUT", path, `{"active":true}`)
	if got, want := u.fixedCosts(6), "400.00 400.00 400.00 0.00 450.00 450.00"; got != want {
		t.Errorf("on again: %s, want %s", got, want)
	}
}

// Scenario 7 of the domain model.
func TestADeletedFixedCostKeepsThePast(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	rent := u.newFixedCost("Rent", "100")

	u.moveTo(time.March)
	if res := u.send("DELETE", "/fixed-costs/"+rent.ID, "", nil); res.status != 200 {
		t.Fatalf("delete: %d %s", res.status, res.raw)
	}
	if got, want := u.fixedCosts(4), "100.00 100.00 100.00 0.00"; got != want {
		t.Errorf("fixed costs = %s, want %s", got, want)
	}
}

// Scenario 10 of the domain model, and the forecast of scenario 9.
func TestFixedCostsCountFromTheirCreationMonth(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.March)
	u.newIncome("Salary", "1000")
	u.newFixedCost("Rent", "300.25")
	u.newFixedCost("Net", "0.25")
	u.s.newExpense(u.token, map[string]any{"name": "a", "amount": "9.50", "date": "2026-03-02"})

	if got := u.summary("2026-02"); got.FixedCostUnrecorded != "0.00" {
		t.Errorf("February = %+v", got)
	}
	want := summaryDTO{Month: "2026-03", Income: "1000.00", Expense: "9.50", Spending: "9.50", Leftover: "990.50", FixedCostUnrecorded: "300.50"}
	if got := u.summary("2026-03"); got != want {
		t.Errorf("March = %+v", got)
	}
	if got := u.summary("2027-07"); got.FixedCostUnrecorded != "300.50" || got.Leftover != "1000.00" {
		t.Errorf("forecast = %+v", got)
	}
}

func TestFixedCostInputIsValidated(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	path := "/fixed-costs/" + u.newFixedCost("Rent", "1").ID

	for _, c := range []struct{ method, path, body, field string }{
		{"POST", "/fixed-costs", `{"name":" ","amount":"1"}`, "name"},
		{"POST", "/fixed-costs", `{"name":"` + strings.Repeat("a", 101) + `","amount":"1"}`, "name"},
		{"POST", "/fixed-costs", `{"name":"x","amount":"0"}`, "amount"},
		{"POST", "/fixed-costs", `{"name":"x"}`, "amount"},
		{"POST", "/fixed-costs", `{"name":"x","amount":"1","installmentCount":0}`, "installmentCount"},
		{"POST", "/fixed-costs", `{"name":"x","amount":"1","installmentCount":601}`, "installmentCount"},
		{"PATCH", path, `{"name":""}`, "name"},
		{"PATCH", path, `{"amount":"1.005"}`, "amount"},
		{"PATCH", path, `{"installmentCount":-1}`, "installmentCount"},
		{"PATCH", path, `{}`, "name"},
		{"PUT", path + "/active", `{}`, "active"},
		{"GET", "/fixed-costs?active=1", "", "active"},
		{"GET", "/fixed-costs?pageSize=" + strconv.Itoa(101), "", "pageSize"},
	} {
		res := u.send(c.method, c.path, c.body, nil)
		if res.status != 400 || res.Code != "VALIDATION_ERROR" || len(res.Errors) != 1 || res.Errors[0].Field != c.field {
			t.Errorf("%s %s %s: %d %s", c.method, c.path, c.body, res.status, res.raw)
		}
	}
	// No Category, Payment Method or due date, and a count is a whole number.
	for _, extra := range []string{`"categoryId":"x"`, `"dueDay":1`, `"userId":"x"`, `"installmentCount":1.5`, `"installmentCount":"2"`} {
		if res := u.send("POST", "/fixed-costs", `{"name":"x","amount":"1",`+extra+`}`, nil); res.status != 400 {
			t.Errorf("%s: %d %s", extra, res.status, res.raw)
		}
	}
}

func TestUsersCannotReachEachOthersFixedCosts(t *testing.T) {
	s := newServer(t)
	owner := s.newUserIn(time.January)
	mine := owner.newFixedCost("Private", "500")
	intruder := s.newUserIn(time.January)

	var listed []fixedCostDTO
	intruder.send("GET", "/fixed-costs", "", &listed)
	if len(listed) != 0 || intruder.summary("2026-01").FixedCostUnrecorded != "0.00" {
		t.Errorf("the intruder sees %+v", listed)
	}
	for _, id := range []string{mine.ID, "00000000-0000-0000-0000-000000000000", "not-an-id"} {
		for _, c := range []struct{ method, path, body string }{
			{"GET", "", ""},
			{"PATCH", "", `{"name":"Taken","amount":"1"}`},
			{"PUT", "/active", `{"active":false}`},
			{"DELETE", "", ""},
		} {
			res := intruder.send(c.method, "/fixed-costs/"+id+c.path, c.body, nil)
			if res.status != 404 || res.Code != "NOT_FOUND" {
				t.Errorf("%s %s%s: %d %s", c.method, id, c.path, res.status, res.raw)
			}
		}
	}

	owner.moveTo(time.January)
	got, _ := json.Marshal(owner.changeFixedCost("GET", "/fixed-costs/"+mine.ID, ""))
	want, _ := json.Marshal(mine)
	if string(got) != string(want) {
		t.Errorf("the owner now has %s", got)
	}
}

func TestFixedCostRoutesNeedAnActiveUser(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	path := "/fixed-costs/" + u.newFixedCost("Rent", "1").ID
	calls := []call{
		{method: "GET", path: "/fixed-costs"},
		{method: "POST", path: "/fixed-costs", body: `{"name":"x","amount":"1"}`},
		{method: "GET", path: path},
		{method: "PATCH", path: path, body: `{"name":"x"}`},
		{method: "PUT", path: path + "/active", body: `{"active":false}`},
		{method: "DELETE", path: path},
	}
	for _, c := range calls {
		if res := s.do(c); res.status != 401 {
			t.Errorf("%s %s without a token: %d %s", c.method, c.path, res.status, res.raw)
		}
	}
	s.deactivate(u.email)
	for _, c := range calls {
		c.bearer = u.token
		if res := s.do(c); res.status != 401 {
			t.Errorf("%s %s deactivated: %d %s", c.method, c.path, res.status, res.raw)
		}
	}
}

func TestFixedCostsCarryACategoryAndPaymentMethod(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.March)
	food := s.newLabel("/categories", u.token, "Food")
	home := s.newLabel("/categories", u.token, "Home")
	card := s.newLabel("/payment-methods", u.token, "Card")

	var rent fixedCostDTO
	res := u.send("POST", "/fixed-costs", `{"name":"Rent","amount":"5000","categoryId":"`+food.ID+`","paymentMethodId":"`+card.ID+`"}`, &rent)
	if res.status != 201 || rent.Category == nil || *rent.Category != food || rent.PaymentMethod == nil || *rent.PaymentMethod != card {
		t.Fatalf("create: %d %s", res.status, res.raw)
	}
	path := "/fixed-costs/" + rent.ID

	// A field that is absent stays; a null clears only its own label.
	if got := u.changeFixedCost("PATCH", path, `{"name":"Flat"}`); got.Category == nil || got.PaymentMethod == nil {
		t.Errorf("an absent label stays: %+v", got)
	}
	if got := u.changeFixedCost("PATCH", path, `{"categoryId":"`+home.ID+`"}`); got.Category == nil || *got.Category != home || got.PaymentMethod == nil {
		t.Errorf("another Category: %+v", got)
	}
	got := u.changeFixedCost("PATCH", path, `{"paymentMethodId":null}`)
	if got.Category == nil || got.PaymentMethod != nil {
		t.Errorf("a null clears the Payment Method only: %+v", got)
	}
	if got := u.changeFixedCost("GET", path, ""); got.Category == nil || *got.Category != home {
		t.Errorf("get: %+v", got)
	}
	var listed []fixedCostDTO
	if res := u.send("GET", "/fixed-costs", "", &listed); res.status != 200 || len(listed) != 1 || listed[0].Category == nil || *listed[0].Category != home {
		t.Errorf("list: %d %s", res.status, res.raw)
	}
	cleared := u.changeFixedCost("PATCH", path, `{"categoryId":null}`)
	if cleared.Category != nil || cleared.PaymentMethod != nil {
		t.Errorf("both cleared: %+v", cleared)
	}
	// A Fixed Cost with none shows none.
	res = u.send("GET", path, "", nil)
	assertFields(t, dataOf(t, res), "active", "amount", "createdMonth", "id", "installmentsPaid", "name")

	// A label that is not a UUID is a validation error.
	res = u.send("POST", "/fixed-costs", `{"name":"x","amount":"1","categoryId":"food"}`, nil)
	if res.status != 400 || res.Code != "VALIDATION_ERROR" || len(res.Errors) != 1 || res.Errors[0].Field != "categoryId" {
		t.Errorf("a bad id: %d %s", res.status, res.raw)
	}
}

func TestFixedCostsRefuseLabelsOfOthers(t *testing.T) {
	s := newServer(t)
	owner, intruder := s.newUserIn(time.March), s.newUserIn(time.March)
	theirs := intruder.newFixedCost("Mine", "10")

	for field, c := range map[string]struct{ path, message string }{
		"categoryId":      {"/categories", "This Category no longer exists"},
		"paymentMethodId": {"/payment-methods", "This Payment Method no longer exists"},
	} {
		foreign := s.newLabel(c.path, owner.token, "Owned")
		for _, id := range []string{foreign.ID, "00000000-0000-0000-0000-000000000000"} {
			for method, path := range map[string]string{"POST": "/fixed-costs", "PATCH": "/fixed-costs/" + theirs.ID} {
				res := intruder.send(method, path, `{"name":"x","amount":"1","`+field+`":"`+id+`"}`, nil)
				if res.status != 422 || res.Code != "BUSINESS_RULE_VIOLATION" || res.Message != c.message {
					t.Errorf("%s %s %s: %d %s", method, field, id, res.status, res.raw)
				}
			}
		}
	}
	for field, message := range map[string]string{
		"categoryId":      "ไม่พบหมวดหมู่นี้แล้ว",
		"paymentMethodId": "ไม่พบวิธีชำระเงินนี้แล้ว",
	} {
		res := s.do(call{method: "POST", path: "/fixed-costs", bearer: intruder.token, language: "th",
			body: `{"name":"x","amount":"1","` + field + `":"00000000-0000-0000-0000-000000000000"}`})
		if res.Message != message {
			t.Errorf("%s in Thai: %d %s", field, res.status, res.raw)
		}
	}
	if got := intruder.changeFixedCost("GET", "/fixed-costs/"+theirs.ID, ""); got.Name != "Mine" || got.Category != nil || got.PaymentMethod != nil {
		t.Errorf("a refused write left %+v", got)
	}
	if res := intruder.send("GET", "/fixed-costs", "", nil); strings.Count(res.raw, `"name":"x"`) != 0 {
		t.Errorf("a refused create left one: %s", res.raw)
	}
}

func TestDeletingALabelKeepsItsFixedCosts(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.March)
	food := s.newLabel("/categories", u.token, "Food")
	card := s.newLabel("/payment-methods", u.token, "Card")
	var rent fixedCostDTO
	if res := u.send("POST", "/fixed-costs", `{"name":"Rent","amount":"5000","categoryId":"`+food.ID+`","paymentMethodId":"`+card.ID+`"}`, &rent); res.status != 201 {
		t.Fatalf("create: %d %s", res.status, res.raw)
	}

	for _, path := range []string{"/categories/" + food.ID, "/payment-methods/" + card.ID} {
		if res := u.send("DELETE", path, "", nil); res.status != 200 {
			t.Fatalf("delete %s: %d %s", path, res.status, res.raw)
		}
	}

	got := u.changeFixedCost("GET", "/fixed-costs/"+rent.ID, "")
	if got.Name != "Rent" || !got.Active || got.Category != nil || got.PaymentMethod != nil {
		t.Errorf("after deleting the labels: %+v", got)
	}
	if total := u.fixedCosts(4); total != "0.00 0.00 5000.00 5000.00" {
		t.Errorf("it keeps counting: %s", total)
	}
}

func TestChangingAFixedCostKeepsItsLabels(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.March)
	food := s.newLabel("/categories", u.token, "Food")
	var rent fixedCostDTO
	if res := u.send("POST", "/fixed-costs", `{"name":"Rent","amount":"5000","categoryId":"`+food.ID+`"}`, &rent); res.status != 201 {
		t.Fatalf("create: %d %s", res.status, res.raw)
	}
	path := "/fixed-costs/" + rent.ID

	// Turning it off and renaming it answer with the label, and leave it in place.
	if got := u.changeFixedCost("PUT", path+"/active", `{"active":false}`); got.Active || got.Category == nil || *got.Category != food {
		t.Errorf("off: %+v", got)
	}
	if got := u.changeFixedCost("PATCH", path, `{"name":"Flat"}`); got.Category == nil || *got.Category != food {
		t.Errorf("rename: %+v", got)
	}
}
