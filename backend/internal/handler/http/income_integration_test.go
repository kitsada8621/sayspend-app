//go:build integration

package http_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

type incomeDTO struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Amount string `json:"amount"`
	Active bool   `json:"active"`
}

type summaryDTO struct {
	Month               string `json:"month"`
	Income              string `json:"income"`
	Expense             string `json:"expense"`
	Spending            string `json:"spending"`
	Leftover            string `json:"leftover"`
	FixedCostUnrecorded string `json:"fixedCostUnrecorded"`
}

// member is a User whose app clock the test moves. An access token does not outlive a move,
// so every move logs in again.
type member struct {
	s               *server
	email, password string
	token           string
}

func (s *server) newUserIn(month time.Month) *member {
	s.t.Helper()
	u := &member{s: s}
	u.email, u.password = s.seedAdmin()
	u.moveTo(month)
	return u
}

// moveTo puts the clock in the middle of a month of 2026.
func (u *member) moveTo(month time.Month) {
	u.s.t.Helper()
	u.s.now = time.Date(2026, month, 15, 12, 0, 0, 0, time.UTC)
	u.token = u.s.login(u.email, u.password).Data.AccessToken
}

func (u *member) send(method, path, body string, data any) reply {
	u.s.t.Helper()
	res := u.s.do(call{method: method, path: path, bearer: u.token, body: body})
	if data != nil && res.status < 300 {
		envelope := struct {
			Data any `json:"data"`
		}{data}
		if err := json.Unmarshal([]byte(res.raw), &envelope); err != nil {
			u.s.t.Fatal(err)
		}
	}
	return res
}

func (u *member) newIncome(name, amount string) incomeDTO {
	u.s.t.Helper()
	var created incomeDTO
	res := u.send("POST", "/incomes", `{"name":"`+name+`","amount":"`+amount+`"}`, &created)
	if res.status != 201 {
		u.s.t.Fatalf("create income: %d %s", res.status, res.raw)
	}
	return created
}

func (u *member) change(method, path, body string) incomeDTO {
	u.s.t.Helper()
	var changed incomeDTO
	if res := u.send(method, path, body, &changed); res.status != 200 {
		u.s.t.Fatalf("%s %s: %d %s", method, path, res.status, res.raw)
	}
	return changed
}

func (u *member) summary(month string) summaryDTO {
	u.s.t.Helper()
	var summary summaryDTO
	if res := u.send("GET", "/months/"+month+"/summary", "", &summary); res.status != 200 {
		u.s.t.Fatalf("summary %s: %d %s", month, res.status, res.raw)
	}
	return summary
}

// incomes lists what the Income of each Month of 2026 is, from January.
func (u *member) incomes(count int) string {
	u.s.t.Helper()
	totals := make([]string, count)
	for i := range totals {
		totals[i] = u.summary(time.Date(2026, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC).Format("2006-01")).Income
	}
	return strings.Join(totals, " ")
}

func TestUsersManageTheirIncomes(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)

	var salary incomeDTO
	res := u.send("POST", "/incomes", `{"name":"  Salary ","amount":"30000"}`, &salary)
	if res.status != 201 || res.Code != "CREATED" || salary.Name != "Salary" || salary.Amount != "30000.00" || !salary.Active {
		t.Fatalf("create: %d %s", res.status, res.raw)
	}
	assertFields(t, dataOf(t, res), "active", "amount", "id", "name")
	path := "/incomes/" + salary.ID

	if got := u.change("PATCH", path, `{"name":"Pay"}`); got.Name != "Pay" || got.Amount != "30000.00" {
		t.Errorf("rename: %+v", got)
	}
	if got := u.change("GET", path, ""); got.Name != "Pay" {
		t.Errorf("get: %+v", got)
	}
	if got := u.change("PUT", path+"/active", `{"active":false}`); got.Active || got.Amount != "30000.00" {
		t.Errorf("off: %+v", got)
	}
	u.newIncome("Rent", "1.50")

	list := func(query string) string {
		var items []incomeDTO
		res := u.send("GET", "/incomes"+query, "", &items)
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
		"": "Pay,Rent", "?active=true": "Rent", "?active=false": "Pay", "?page=2&pageSize=1": "Rent",
	} {
		if got := list(query); got != want {
			t.Errorf("list %q = %s, want %s", query, got, want)
		}
	}

	if res := u.send("DELETE", path, "", nil); res.status != 200 || res.Code != "SUCCESS" {
		t.Fatalf("delete: %d %s", res.status, res.raw)
	}
	if got := list(""); got != "Rent" {
		t.Errorf("after delete = %s", got)
	}
	for method, body := range map[string]string{"GET": "", "PATCH": `{"name":"x"}`, "DELETE": ""} {
		if res := u.send(method, path, body, nil); res.status != 404 {
			t.Errorf("%s a deleted Income: %d %s", method, res.status, res.raw)
		}
	}
}

// Scenario 4 of the domain model.
func TestAnEditedSalaryLeavesPastMonths(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	salary := u.newIncome("Salary", "30000")

	u.moveTo(time.March)
	u.change("PATCH", "/incomes/"+salary.ID, `{"amount":"31000"}`)
	if got := u.change("PATCH", "/incomes/"+salary.ID, `{"amount":"32000"}`); got.Amount != "32000.00" {
		t.Errorf("edit: %+v", got)
	}

	if got, want := u.incomes(4), "30000.00 30000.00 32000.00 32000.00"; got != want {
		t.Errorf("incomes = %s, want %s", got, want)
	}
}

// Scenario 5 of the domain model.
func TestANewSalaryReplacesTheOldOne(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	old := u.newIncome("Old", "30000")

	u.moveTo(time.March)
	u.change("PUT", "/incomes/"+old.ID+"/active", `{"active":false}`)
	u.newIncome("New", "40000")
	if got, want := u.incomes(4), "30000.00 30000.00 40000.00 40000.00"; got != want {
		t.Errorf("incomes = %s, want %s", got, want)
	}

	// The latest action of a Month wins.
	u.change("PUT", "/incomes/"+old.ID+"/active", `{"active":true}`)
	if got, want := u.incomes(3), "30000.00 30000.00 70000.00"; got != want {
		t.Errorf("back on: %s, want %s", got, want)
	}

	// Deleting keeps the past.
	if res := u.send("DELETE", "/incomes/"+old.ID, "", nil); res.status != 200 {
		t.Fatalf("delete: %d %s", res.status, res.raw)
	}
	if got, want := u.incomes(4), "30000.00 30000.00 40000.00 40000.00"; got != want {
		t.Errorf("after delete: %s, want %s", got, want)
	}
}

// Scenario 9 of the domain model, with an Expense. There are no Occurrences yet.
func TestMonthSummary(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.March)

	empty := summaryDTO{Month: "2026-03", Income: "0.00", Expense: "0.00", Spending: "0.00", Leftover: "0.00", FixedCostUnrecorded: "0.00"}
	if got := u.summary("2026-03"); got != empty {
		t.Errorf("empty = %+v", got)
	}

	u.newIncome("Salary", "100")
	u.s.newExpense(u.token, map[string]any{"name": "a", "amount": "120.25", "date": "2026-03-31"})
	u.s.newExpense(u.token, map[string]any{"name": "b", "amount": "0.25", "date": "2026-03-01"})
	u.s.newExpense(u.token, map[string]any{"name": "c", "amount": "7", "date": "2026-04-01"})

	want := summaryDTO{Month: "2026-03", Income: "100.00", Expense: "120.50", Spending: "120.50", Leftover: "-20.50", FixedCostUnrecorded: "0.00"}
	res := u.send("GET", "/months/2026-03/summary", "", nil)
	assertFields(t, dataOf(t, res), "expense", "fixedCostUnrecorded", "income", "leftover", "month", "spending")
	if got := u.summary("2026-03"); got != want {
		t.Errorf("March = %+v", got)
	}
	// Next year is a forecast from the Income that is Active.
	if got := u.summary("2027-07"); got.Income != "100.00" || got.Leftover != "100.00" {
		t.Errorf("forecast = %+v", got)
	}
	if got := u.summary("2026-02"); got.Income != "0.00" {
		t.Errorf("before the Income = %+v", got)
	}

	for _, month := range []string{"2026-13", "2026-3", "march"} {
		res := u.send("GET", "/months/"+month+"/summary", "", nil)
		if res.status != 400 || res.Code != "VALIDATION_ERROR" || len(res.Errors) != 1 || res.Errors[0].Field != "month" {
			t.Errorf("%s: %d %s", month, res.status, res.raw)
		}
	}
}

func TestIncomeInputIsValidated(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	path := "/incomes/" + u.newIncome("Salary", "1").ID

	for _, c := range []struct{ method, path, body, field string }{
		{"POST", "/incomes", `{"name":" ","amount":"1"}`, "name"},
		{"POST", "/incomes", `{"name":"` + strings.Repeat("a", 101) + `","amount":"1"}`, "name"},
		{"POST", "/incomes", `{"name":"x","amount":"0"}`, "amount"},
		{"POST", "/incomes", `{"name":"x"}`, "amount"},
		{"PATCH", path, `{"name":""}`, "name"},
		{"PATCH", path, `{"amount":"1.005"}`, "amount"},
		{"PATCH", path, `{}`, "name"},
		{"PUT", path + "/active", `{}`, "active"},
		{"GET", "/incomes?active=1", "", "active"},
		{"GET", "/incomes?pageSize=101", "", "pageSize"},
	} {
		res := u.send(c.method, c.path, c.body, nil)
		if res.status != 400 || res.Code != "VALIDATION_ERROR" || len(res.Errors) != 1 || res.Errors[0].Field != c.field {
			t.Errorf("%s %s %s: %d %s", c.method, c.path, c.body, res.status, res.raw)
		}
	}
	if res := u.send("POST", "/incomes", `{"name":"x","amount":"1","userId":"y"}`, nil); res.status != 400 {
		t.Errorf("userId in the body: %d %s", res.status, res.raw)
	}
}

func TestUsersCannotReachEachOthersIncomes(t *testing.T) {
	s := newServer(t)
	owner := s.newUserIn(time.January)
	mine := owner.newIncome("Private", "500")
	intruder := s.newUserIn(time.January)

	var listed []incomeDTO
	intruder.send("GET", "/incomes", "", &listed)
	if len(listed) != 0 || intruder.summary("2026-01").Income != "0.00" {
		t.Errorf("the intruder sees %+v", listed)
	}
	for _, id := range []string{mine.ID, "00000000-0000-0000-0000-000000000000", "not-an-id"} {
		for _, c := range []struct{ method, path, body string }{
			{"GET", "", ""},
			{"PATCH", "", `{"name":"Taken","amount":"1"}`},
			{"PUT", "/active", `{"active":false}`},
			{"DELETE", "", ""},
		} {
			res := intruder.send(c.method, "/incomes/"+id+c.path, c.body, nil)
			if res.status != 404 || res.Code != "NOT_FOUND" {
				t.Errorf("%s %s%s: %d %s", c.method, id, c.path, res.status, res.raw)
			}
		}
	}

	owner.moveTo(time.January)
	if got := owner.change("GET", "/incomes/"+mine.ID, ""); got != mine {
		t.Errorf("the owner now has %+v", got)
	}
}

func TestIncomeRoutesNeedAnActiveUser(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	path := "/incomes/" + u.newIncome("Salary", "1").ID
	calls := []call{
		{method: "GET", path: "/incomes"},
		{method: "POST", path: "/incomes", body: `{"name":"x","amount":"1"}`},
		{method: "GET", path: path},
		{method: "PATCH", path: path, body: `{"name":"x"}`},
		{method: "PUT", path: path + "/active", body: `{"active":false}`},
		{method: "DELETE", path: path},
		{method: "GET", path: "/months/2026-01/summary"},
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
