//go:build integration

package http_test

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

type dashboardDTO struct {
	Summary summaryDTO `json:"summary"`
	Pie     []struct {
		Kind     string    `json:"kind"`
		Category *labelDTO `json:"category"`
		Amount   string    `json:"amount"`
		Percent  float64   `json:"percent"`
	} `json:"pie"`
	Bars []struct {
		Month    string `json:"month"`
		Income   string `json:"income"`
		Spending string `json:"spending"`
	} `json:"bars"`
}

func (u *member) dashboard(query string) dashboardDTO {
	u.s.t.Helper()
	var got dashboardDTO
	if res := u.send("GET", "/dashboard"+query, "", &got); res.status != 200 {
		u.s.t.Fatalf("dashboard %s: %d %s", query, res.status, res.raw)
	}
	return got
}

func (d dashboardDTO) pie() string {
	slices := make([]string, len(d.Pie))
	for i, s := range d.Pie {
		name := s.Kind
		if s.Category != nil {
			name += ":" + s.Category.Name
		}
		slices[i] = fmt.Sprintf("%s=%s(%.2f)", name, s.Amount, s.Percent)
	}
	return strings.Join(slices, " ")
}

func (d dashboardDTO) bars() string {
	bars := make([]string, len(d.Bars))
	for i, b := range d.Bars {
		bars[i] = b.Month + " " + b.Income + "/" + b.Spending
	}
	return strings.Join(bars, ", ")
}

func TestTheDashboardAddsUpAMonthAndTheFiveBeforeIt(t *testing.T) {
	s := newServer(t)
	u := s.newUserIn(time.January)
	u.newIncome("Salary", "1000")

	u.moveTo(time.March)
	var loan fixedCostDTO
	if res := u.send("POST", "/fixed-costs", `{"name":"Loan","amount":"400"}`, &loan); res.status != 201 {
		t.Fatalf("fixed cost: %d %s", res.status, res.raw)
	}
	food := s.newLabel("/categories", u.token, "Food")
	travel := s.newLabel("/categories", u.token, "Travel")
	for _, e := range []struct{ date, amount, category string }{
		{"2026-03-31", "50", travel.ID},
		{"2026-03-01", "60", food.ID},
		{"2026-03-10", "40", food.ID},
		{"2026-03-10", "50", ""},
		{"2026-02-28", "70", food.ID},
		// Outside the six Months of every request below.
		{"2025-09-30", "999", food.ID},
	} {
		body := map[string]any{"name": "x", "amount": e.amount, "date": e.date}
		if e.category != "" {
			body["categoryId"] = e.category
		}
		s.newExpense(u.token, body)
	}

	// Without a month it is the current one.
	march := u.dashboard("")
	if want := (summaryDTO{Month: "2026-03", Income: "1000.00", Expense: "200.00", Spending: "200.00", Leftover: "800.00", FixedCostUnrecorded: "400.00"}); march.Summary != want {
		t.Errorf("summary = %+v", march.Summary)
	}
	if want := "category:Food=100.00(50.00) category:Travel=50.00(25.00) uncategorized=50.00(25.00)"; march.pie() != want {
		t.Errorf("pie = %s", march.pie())
	}
	if want := "2025-10 0.00/0.00, 2025-11 0.00/0.00, 2025-12 0.00/0.00, 2026-01 1000.00/0.00, 2026-02 1000.00/70.00, 2026-03 1000.00/200.00"; march.bars() != want {
		t.Errorf("bars = %s", march.bars())
	}
	if got := u.summary("2026-03"); got != march.Summary {
		t.Errorf("month summary %+v differs from %+v", got, march.Summary)
	}

	// Fixed Costs are not spending: the forecast Leftover is the Income, and the bills to come
	// are information only.
	future := u.dashboard("?month=2026-08")
	if future.Summary.Spending != "0.00" || future.Summary.Leftover != "1000.00" || future.Summary.FixedCostUnrecorded != "400.00" || future.pie() != "" {
		t.Errorf("future = %+v %s", future.Summary, future.pie())
	}
	if want := "2026-03 1000.00/200.00, 2026-04 1000.00/0.00, 2026-05 1000.00/0.00, 2026-06 1000.00/0.00, 2026-07 1000.00/0.00, 2026-08 1000.00/0.00"; future.bars() != want {
		t.Errorf("future bars = %s", future.bars())
	}

	// Nothing spent: an empty pie, not a missing one.
	empty := u.dashboard("?month=2025-01")
	if empty.Pie == nil || len(empty.Pie) != 0 || len(empty.Bars) != 6 {
		t.Errorf("empty = %+v", empty)
	}
	// The first Month there is still has six bars.
	if first := u.dashboard("?month=0001-01"); len(first.Bars) != 6 {
		t.Errorf("first month = %+v", first)
	}

	if res := u.send("GET", "/dashboard?month=2026-13", "", nil); res.status != 400 || res.Code != "VALIDATION_ERROR" {
		t.Errorf("bad month: %d %s", res.status, res.raw)
	}
	other := s.do(call{method: "GET", path: "/dashboard?month=2026-03", bearer: s.userToken()})
	if other.status != 200 || strings.Contains(other.raw, "Food") || strings.Contains(other.raw, "1000.00") {
		t.Errorf("another user: %d %s", other.status, other.raw)
	}
	if res := s.do(call{method: "GET", path: "/dashboard"}); res.status != 401 {
		t.Errorf("no token: %d %s", res.status, res.raw)
	}
}
