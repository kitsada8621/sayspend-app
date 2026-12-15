//go:build integration

package http_test

import (
	"encoding/json"
	"maps"
	"strings"
	"testing"
	"time"
)

type expenseDTO struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Amount        string    `json:"amount"`
	Date          string    `json:"date"`
	Category      *labelDTO `json:"category"`
	PaymentMethod *labelDTO `json:"paymentMethod"`
	Paid          bool      `json:"paid"`
	Note          string    `json:"note"`
}

// writeExpense sends body as JSON and returns the Expense of the answer.
func (s *server) writeExpense(method, path, bearer string, body map[string]any) (reply, expenseDTO) {
	s.t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		s.t.Fatal(err)
	}
	res := s.do(call{method: method, path: path, bearer: bearer, body: string(raw)})
	var data struct {
		Data expenseDTO `json:"data"`
	}
	if err := json.Unmarshal([]byte(res.raw), &data); err != nil {
		s.t.Fatal(err)
	}
	return res, data.Data
}

func (s *server) newExpense(bearer string, body map[string]any) expenseDTO {
	s.t.Helper()
	res, created := s.writeExpense("POST", "/expenses", bearer, body)
	if res.status != 201 {
		s.t.Fatalf("create expense: %d %s", res.status, res.raw)
	}
	return created
}

func TestUsersRecordExpenses(t *testing.T) {
	s := newServer(t)
	token := s.userToken()

	res, plain := s.writeExpense("POST", "/expenses", token,
		map[string]any{"name": "  Coffee ", "amount": "65", "date": "2020-02-29"})
	if res.status != 201 || res.Code != "CREATED" {
		t.Fatalf("create: %d %s", res.status, res.raw)
	}
	// Nothing that was left out is shown, and an Expense starts unpaid.
	assertFields(t, dataOf(t, res), "amount", "createdAt", "date", "id", "name", "paid", "updatedAt")
	if plain.Name != "Coffee" || plain.Amount != "65.00" || plain.Date != "2020-02-29" || plain.Paid {
		t.Errorf("created = %+v", plain)
	}

	food := s.newLabel("/categories", token, "Food")
	cash := s.newLabel("/payment-methods", token, "Cash")
	res, updated := s.writeExpense("PUT", "/expenses/"+plain.ID, token, map[string]any{
		"name": "Dinner", "amount": "9999999999999999.99", "date": "2099-12-31",
		"categoryId": food.ID, "paymentMethodId": cash.ID, "paid": true, "note": "  with friends\nupstairs ",
	})
	if res.status != 200 || res.Code != "SUCCESS" {
		t.Fatalf("update: %d %s", res.status, res.raw)
	}
	res = s.do(call{method: "GET", path: "/expenses/" + plain.ID, bearer: token})
	_, got := s.writeExpense("GET", "/expenses/"+plain.ID, token, nil)
	if res.status != 200 || got.Name != "Dinner" || got.Amount != "9999999999999999.99" || got.Date != "2099-12-31" ||
		!got.Paid || got.Note != "with friends\nupstairs" ||
		got.Category == nil || *got.Category != food || got.PaymentMethod == nil || *got.PaymentMethod != cash {
		t.Errorf("get: %s", res.raw)
	}
	if updated.Category == nil || updated.Category.Name != "Food" {
		t.Errorf("the update answers %+v", updated)
	}

	// Replacing without the optional fields clears them.
	_, cleared := s.writeExpense("PUT", "/expenses/"+plain.ID, token,
		map[string]any{"name": "Dinner", "amount": "0.01", "date": "2026-01-01", "categoryId": nil, "note": nil})
	if cleared.Category != nil || cleared.PaymentMethod != nil || cleared.Paid || cleared.Note != "" || cleared.Amount != "0.01" {
		t.Errorf("cleared = %+v", cleared)
	}

	del := call{method: "DELETE", path: "/expenses/" + plain.ID, bearer: token}
	if res := s.do(del); res.status != 200 || res.Code != "SUCCESS" {
		t.Fatalf("delete: %d %s", res.status, res.raw)
	}
	del.method = "GET"
	if res := s.do(del); res.status != 404 || res.Code != "NOT_FOUND" {
		t.Errorf("get deleted: %d %s", res.status, res.raw)
	}
}

func TestExpenseInputIsValidated(t *testing.T) {
	s := newServer(t)
	token := s.userToken()
	valid := map[string]any{"name": "Coffee", "amount": "65.50", "date": "2026-01-02"}
	existing := s.newExpense(token, valid)

	const badAmount = "Enter an amount greater than 0 with at most 2 decimals"
	long := func(n int) string { return strings.Repeat("ก", n) }
	for _, c := range []struct {
		field   string
		value   any
		message string
	}{
		{"name", "  ", "This field is required"},
		{"name", long(101), "This value is too long"},
		{"name", "a\x00b", "This value is not valid"},
		{"amount", "", "This field is required"},
		{"amount", "0", badAmount},
		{"amount", "0.00", badAmount},
		{"amount", "-5", badAmount},
		{"amount", "1.005", badAmount},
		{"amount", "1e3", badAmount},
		{"amount", "1,000", badAmount},
		{"amount", "10000000000000000", badAmount},
		{"date", "", "This field is required"},
		{"date", "2026-02-30", "This value is not valid"},
		{"date", "0000-01-01", "This value is not valid"},
		{"date", "2026-01-02T00:00:00Z", "This value is not valid"},
		{"categoryId", "food", "This value is not valid"},
		{"paymentMethodId", "", "This value is not valid"},
		{"note", long(501), "This value is too long"},
		{"note", "a\x00b", "This value is not valid"},
	} {
		body := maps.Clone(valid)
		body[c.field] = c.value
		for method, path := range map[string]string{"POST": "/expenses", "PUT": "/expenses/" + existing.ID} {
			res, _ := s.writeExpense(method, path, token, body)
			if res.status != 400 || res.Code != "VALIDATION_ERROR" || len(res.Errors) != 1 ||
				res.Errors[0].Field != c.field || res.Errors[0].Message != c.message {
				t.Errorf("%s %s=%q: %d %s", method, c.field, c.value, res.status, res.raw)
			}
		}
	}
	thai := s.do(call{method: "POST", path: "/expenses", bearer: token, language: "th",
		body: `{"name":"x","amount":"0","date":"2026-01-02"}`})
	if len(thai.Errors) != 1 || thai.Errors[0].Message != "กรุณากรอกจำนวนเงินที่มากกว่า 0 และมีทศนิยมไม่เกิน 2 ตำแหน่ง" {
		t.Errorf("in Thai: %d %s", thai.status, thai.raw)
	}
	// Money is never a JSON number, and the owner cannot be chosen.
	for name, body := range map[string]string{
		"a number": `{"name":"x","amount":65,"date":"2026-01-02"}`,
		"userId":   `{"name":"x","amount":"65","date":"2026-01-02","userId":"y"}`,
	} {
		if res := s.do(call{method: "POST", path: "/expenses", bearer: token, body: body}); res.status != 400 {
			t.Errorf("%s: %d %s", name, res.status, res.raw)
		}
	}
}

type expensePage struct {
	Data []expenseDTO `json:"data"`
	Meta struct {
		Page        int    `json:"page"`
		PageSize    int    `json:"pageSize"`
		TotalItems  int    `json:"totalItems"`
		TotalPages  int    `json:"totalPages"`
		TotalAmount string `json:"totalAmount"`
	} `json:"meta"`
}

// listExpenses returns the names of the page, in order.
func (s *server) listExpenses(bearer, query string) (string, expensePage, reply) {
	s.t.Helper()
	res := s.do(call{method: "GET", path: "/expenses" + query, bearer: bearer})
	var page expensePage
	if res.status != 200 {
		return "", page, res
	}
	if err := json.Unmarshal([]byte(res.raw), &page); err != nil {
		s.t.Fatal(err)
	}
	names := make([]string, len(page.Data))
	for i, item := range page.Data {
		names[i] = item.Name
	}
	return strings.Join(names, ","), page, res
}

func TestExpensesAreFilteredAndTotalled(t *testing.T) {
	s := newServer(t)
	// 31 December 18:00 UTC is already January in the app's timezone.
	s.now = time.Date(2026, 12, 31, 18, 0, 0, 0, time.UTC)
	token := s.userToken()
	food := s.newLabel("/categories", token, "Food")
	cash := s.newLabel("/payment-methods", token, "Cash")

	for _, e := range []map[string]any{
		{"name": "nov", "amount": "1000", "date": "2026-11-30"},
		{"name": "first", "amount": "0.10", "date": "2026-12-01", "categoryId": food.ID},
		{"name": "mid", "amount": "0.20", "date": "2026-12-15", "paymentMethodId": cash.ID, "paid": true},
		{"name": "last", "amount": "100", "date": "2026-12-31", "categoryId": food.ID, "paymentMethodId": cash.ID},
		{"name": "jan", "amount": "5", "date": "2027-01-01"},
	} {
		s.newExpense(token, e)
	}

	for _, c := range []struct{ query, names, total string }{
		{"", "jan", "5.00"}, // the current Month
		{"?month=2026-12", "last,mid,first", "100.30"},
		{"?month=2025-01", "", "0.00"},
		{"?from=2026-11-30&to=2026-12-01", "first,nov", "1000.10"},
		{"?from=2026-12-31", "jan,last", "105.00"},
		{"?to=2026-11-30", "nov", "1000.00"},
		{"?month=2026-12&categoryId=" + food.ID, "last,first", "100.10"},
		{"?month=2026-12&categoryId=none", "mid", "0.20"},
		{"?month=2026-12&paymentMethodId=" + strings.ToUpper(cash.ID), "last,mid", "100.20"},
		{"?month=2026-12&paymentMethodId=none", "first", "0.10"},
		{"?month=2026-12&paid=true", "mid", "0.20"},
		{"?month=2026-12&paid=false", "last,first", "100.10"},
		{"?month=2026-12&categoryId=" + food.ID + "&paymentMethodId=none", "first", "0.10"},
		// Several values of one filter match any of them, "none" included.
		{"?month=2026-12&categoryId=" + food.ID + "&categoryId=none", "last,mid,first", "100.30"},
		{"?month=2026-12&categoryId=none&categoryId=none", "mid", "0.20"},
		{"?month=2026-12&paymentMethodId=" + cash.ID + "&paymentMethodId=none", "last,mid,first", "100.30"},
		{"?month=2026-12&categoryId=" + food.ID + "&categoryId=" + food.ID, "last,first", "100.10"},
		{"?month=2026-12&categoryId=" + food.ID + "&categoryId=none&paymentMethodId=" + cash.ID, "last,mid", "100.20"},
	} {
		names, page, res := s.listExpenses(token, c.query)
		if res.status != 200 || names != c.names || page.Meta.TotalAmount != c.total {
			t.Errorf("%q: %d %s", c.query, res.status, res.raw)
		}
	}

	// The total and the count cover every page.
	names, page, _ := s.listExpenses(token, "?month=2026-12&page=2&pageSize=2")
	if m := page.Meta; names != "first" || m.Page != 2 || m.PageSize != 2 || m.TotalItems != 3 || m.TotalPages != 2 || m.TotalAmount != "100.30" {
		t.Errorf("page 2: %s %+v", names, m)
	}
	if _, _, res := s.listExpenses(token, "?month=2025-01"); !strings.Contains(res.raw, `"data":[]`) {
		t.Errorf("empty: %s", res.raw)
	}

	for query, field := range map[string]string{
		"?month=2026-13":                              "month",
		"?month=2026-12&from=2026-12-01":              "month",
		"?from=yesterday":                             "from",
		"?from=2026-12-02&to=2026-12-01":              "to",
		"?categoryId=food":                            "categoryId",
		"?paymentMethodId=0":                          "paymentMethodId",
		"?categoryId=" + food.ID + "&categoryId=food": "categoryId",
		"?paymentMethodId=none&paymentMethodId=0":     "paymentMethodId",
		"?paid=1":       "paid",
		"?pageSize=101": "pageSize",
	} {
		_, _, res := s.listExpenses(token, query)
		if res.status != 400 || res.Code != "VALIDATION_ERROR" || len(res.Errors) != 1 || res.Errors[0].Field != field {
			t.Errorf("%q: %d %s", query, res.status, res.raw)
		}
	}
}

func TestExpenseLabelFiltersTakeAtMostFiftyValues(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	token := s.login(email, password).Data.AccessToken

	many := func(name string, n int) string {
		query := "?month=2026-12"
		for i := 0; i < n; i++ {
			query += "&" + name + "=00000000-0000-0000-0000-000000000000"
		}
		return query
	}
	for _, name := range []string{"categoryId", "paymentMethodId"} {
		if _, _, res := s.listExpenses(token, many(name, 50)); res.status != 200 {
			t.Errorf("50 %s: %d %s", name, res.status, res.raw)
		}
		_, _, res := s.listExpenses(token, many(name, 51))
		if res.status != 400 || res.Code != "VALIDATION_ERROR" || len(res.Errors) != 1 || res.Errors[0].Field != name {
			t.Errorf("51 %s: %d %s", name, res.status, res.raw)
		}
	}
}

func TestUsersCannotReachEachOthersExpenses(t *testing.T) {
	s := newServer(t)
	owner, intruder := s.userToken(), s.userToken()
	body := map[string]any{"name": "Private", "amount": "1", "date": "2026-12-01"}
	mine := s.newExpense(owner, body)
	theirs := s.newExpense(intruder, body)

	if names, page, _ := s.listExpenses(intruder, "?month=2026-12"); names != "Private" || page.Meta.TotalItems != 1 || page.Data[0].ID != theirs.ID {
		t.Errorf("the intruder lists %+v", page)
	}
	for _, id := range []string{mine.ID, "00000000-0000-0000-0000-000000000000", "not-an-id"} {
		for _, method := range []string{"GET", "PUT", "DELETE"} {
			res, _ := s.writeExpense(method, "/expenses/"+id, intruder, body)
			if res.status != 404 || res.Code != "NOT_FOUND" {
				t.Errorf("%s %s: %d %s", method, id, res.status, res.raw)
			}
		}
	}

	// Another User's label is refused like one that does not exist.
	for field, c := range map[string]struct{ path, message string }{
		"categoryId":      {"/categories", "This Category no longer exists"},
		"paymentMethodId": {"/payment-methods", "This Payment Method no longer exists"},
	} {
		foreign := s.newLabel(c.path, owner, "Owned")
		for _, id := range []string{foreign.ID, "00000000-0000-0000-0000-000000000000"} {
			naming := maps.Clone(body)
			naming[field] = id
			for method, path := range map[string]string{"POST": "/expenses", "PUT": "/expenses/" + theirs.ID} {
				res, _ := s.writeExpense(method, path, intruder, naming)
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
		res := s.do(call{method: "POST", path: "/expenses", bearer: intruder, language: "th",
			body: `{"name":"x","amount":"1","date":"2026-12-01","` + field + `":"00000000-0000-0000-0000-000000000000"}`})
		if res.Message != message {
			t.Errorf("%s in Thai: %d %s", field, res.status, res.raw)
		}
	}
	if names, _, _ := s.listExpenses(intruder, "?month=2026-12"); names != "Private" {
		t.Errorf("a refused write left %q", names)
	}
	_, kept := s.writeExpense("GET", "/expenses/"+mine.ID, owner, nil)
	if kept.Name != "Private" || kept.Category != nil {
		t.Errorf("the owner now has %+v", kept)
	}
}

func TestDeletingALabelKeepsItsExpenses(t *testing.T) {
	s := newServer(t)
	token := s.userToken()
	food := s.newLabel("/categories", token, "Food")
	cash := s.newLabel("/payment-methods", token, "Cash")
	spent := s.newExpense(token, map[string]any{
		"name": "Lunch", "amount": "80", "date": "2026-12-01", "categoryId": food.ID, "paymentMethodId": cash.ID,
	})

	for _, path := range []string{"/categories/" + food.ID, "/payment-methods/" + cash.ID} {
		if res := s.do(call{method: "DELETE", path: path, bearer: token}); res.status != 200 {
			t.Fatalf("delete %s: %d %s", path, res.status, res.raw)
		}
	}

	names, page, res := s.listExpenses(token, "?month=2026-12&categoryId=none&paymentMethodId=none")
	if names != "Lunch" || page.Data[0].ID != spent.ID || page.Data[0].Category != nil || page.Data[0].PaymentMethod != nil {
		t.Errorf("after deleting the labels: %s", res.raw)
	}
}

func TestExpenseRoutesNeedAnActiveUser(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	token := s.login(email, password).Data.AccessToken
	body := `{"name":"Kept","amount":"1","date":"2026-12-01"}`
	mine := s.newExpense(token, map[string]any{"name": "Kept", "amount": "1", "date": "2026-12-01"})
	calls := []call{
		{method: "GET", path: "/expenses"},
		{method: "POST", path: "/expenses", body: body},
		{method: "GET", path: "/expenses/" + mine.ID},
		{method: "PUT", path: "/expenses/" + mine.ID, body: body},
		{method: "DELETE", path: "/expenses/" + mine.ID},
	}
	for _, c := range calls {
		if res := s.do(c); res.status != 401 {
			t.Errorf("%s without a token: %d %s", c.method, res.status, res.raw)
		}
	}
	s.deactivate(email)
	for _, c := range calls {
		c.bearer = token
		if res := s.do(c); res.status != 401 {
			t.Errorf("%s deactivated: %d %s", c.method, res.status, res.raw)
		}
	}
}
