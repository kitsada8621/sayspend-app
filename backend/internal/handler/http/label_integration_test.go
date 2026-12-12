//go:build integration

package http_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// Categories and Payment Methods behave the same, so every test runs on both.
var labelPaths = []string{"/categories", "/payment-methods"}

type labelDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type labelPage struct {
	Data []map[string]any `json:"data"`
	Meta struct {
		Page       int `json:"page"`
		PageSize   int `json:"pageSize"`
		TotalItems int `json:"totalItems"`
		TotalPages int `json:"totalPages"`
	} `json:"meta"`
}

// userToken creates a fresh User and logs them in.
func (s *server) userToken() string {
	s.t.Helper()
	email, password := s.seedAdmin()
	return s.login(email, password).Data.AccessToken
}

func (s *server) writeLabel(method, path, bearer, name string) (reply, labelDTO) {
	s.t.Helper()
	body, err := json.Marshal(map[string]string{"name": name})
	if err != nil {
		s.t.Fatal(err)
	}
	res := s.do(call{method: method, path: path, bearer: bearer, body: string(body)})
	var data struct {
		Data labelDTO `json:"data"`
	}
	if err := json.Unmarshal([]byte(res.raw), &data); err != nil {
		s.t.Fatal(err)
	}
	return res, data.Data
}

func (s *server) newLabel(path, bearer, name string) labelDTO {
	s.t.Helper()
	res, created := s.writeLabel("POST", path, bearer, name)
	if res.status != 201 {
		s.t.Fatalf("create %q: %d %s", name, res.status, res.raw)
	}
	return created
}

func (s *server) listLabels(path, bearer, query string) (names []string, page labelPage, res reply) {
	s.t.Helper()
	res = s.do(call{method: "GET", path: path + query, bearer: bearer})
	if res.status != 200 {
		return nil, page, res
	}
	if err := json.Unmarshal([]byte(res.raw), &page); err != nil {
		s.t.Fatal(err)
	}
	for _, item := range page.Data {
		assertFields(s.t, item, "id", "name")
		name, _ := item["name"].(string)
		names = append(names, name)
	}
	return names, page, res
}

func TestUsersManageTheirLabels(t *testing.T) {
	s := newServer(t)
	for _, path := range labelPaths {
		t.Run(path, func(t *testing.T) {
			s.t = t
			token := s.userToken()

			// A User starts with none.
			_, page, res := s.listLabels(path, token, "")
			if res.status != 200 || !strings.Contains(res.raw, `"data":[]`) || page.Meta.TotalItems != 0 {
				t.Fatalf("a new User: %d %s", res.status, res.raw)
			}

			res, created := s.writeLabel("POST", path, token, "  Travel ")
			if res.status != 201 || res.Code != "CREATED" || created.Name != "Travel" || created.ID == "" {
				t.Fatalf("create: %d %s", res.status, res.raw)
			}
			assertFields(t, dataOf(t, res), "id", "name")
			s.newLabel(path, token, "อาหาร")
			s.newLabel(path, token, "bills")

			res, renamed := s.writeLabel("PUT", path+"/"+created.ID, token, "Trips")
			if res.status != 200 || res.Code != "SUCCESS" || renamed != (labelDTO{ID: created.ID, Name: "Trips"}) {
				t.Fatalf("rename: %d %s", res.status, res.raw)
			}
			// Changing only the case of its own name is not a duplicate.
			if res, _ := s.writeLabel("PUT", path+"/"+created.ID, token, "TRIPS"); res.status != 200 {
				t.Errorf("case change: %d %s", res.status, res.raw)
			}

			names, page, _ := s.listLabels(path, token, "")
			if got := strings.Join(names, ","); got != "bills,TRIPS,อาหาร" {
				t.Errorf("names = %s", got)
			}
			if m := page.Meta; m.Page != 1 || m.PageSize != 20 || m.TotalItems != 3 || m.TotalPages != 1 {
				t.Errorf("meta = %+v", m)
			}
			names, page, _ = s.listLabels(path, token, "?page=2&pageSize=2")
			if len(names) != 1 || names[0] != "อาหาร" || page.Meta.TotalPages != 2 {
				t.Errorf("second page = %v %+v", names, page.Meta)
			}

			del := call{method: "DELETE", path: path + "/" + created.ID, bearer: token}
			if res := s.do(del); res.status != 200 || res.Code != "SUCCESS" || strings.Contains(res.raw, `"data"`) {
				t.Fatalf("delete: %d %s", res.status, res.raw)
			}
			if res := s.do(del); res.status != 404 || res.Code != "NOT_FOUND" {
				t.Errorf("delete again: %d %s", res.status, res.raw)
			}
			if names, _, _ := s.listLabels(path, token, ""); len(names) != 2 {
				t.Errorf("after delete = %v", names)
			}
		})
	}
}

func TestLabelNamesAreUniquePerUser(t *testing.T) {
	s := newServer(t)
	for _, path := range labelPaths {
		t.Run(path, func(t *testing.T) {
			s.t = t
			token, other := s.userToken(), s.userToken()
			s.newLabel(path, token, "Food")
			second := s.newLabel(path, token, "Home")

			for name, res := range map[string]reply{
				"create": first(s.writeLabel("POST", path, token, " fOOd ")),
				"rename": first(s.writeLabel("PUT", path+"/"+second.ID, token, "FOOD")),
			} {
				if res.status != 409 || res.Code != "CONFLICT" || res.Message != "This name is already in use" {
					t.Errorf("%s: %d %s", name, res.status, res.raw)
				}
			}
			thai := s.do(call{method: "POST", path: path, bearer: token, body: `{"name":"food"}`, language: "th"})
			if thai.Message != "ชื่อนี้ถูกใช้แล้ว" {
				t.Errorf("in Thai: %d %s", thai.status, thai.raw)
			}
			s.newLabel(path, other, "Food")
		})
	}
	// The two lists are separate.
	token := s.userToken()
	s.newLabel("/categories", token, "Cash")
	s.newLabel("/payment-methods", token, "Cash")
}

func first(res reply, _ labelDTO) reply { return res }

func TestUsersCannotReachEachOthersLabels(t *testing.T) {
	s := newServer(t)
	for _, path := range labelPaths {
		t.Run(path, func(t *testing.T) {
			s.t = t
			owner, intruder := s.userToken(), s.userToken()
			mine := s.newLabel(path, owner, "Private")

			if names, page, _ := s.listLabels(path, intruder, ""); len(names) != 0 || page.Meta.TotalItems != 0 {
				t.Errorf("listed: %v", names)
			}
			for _, id := range []string{mine.ID, "00000000-0000-0000-0000-000000000000", "not-an-id"} {
				if res, _ := s.writeLabel("PUT", path+"/"+id, intruder, "Taken over"); res.status != 404 || res.Code != "NOT_FOUND" {
					t.Errorf("rename %s: %d %s", id, res.status, res.raw)
				}
				if res := s.do(call{method: "DELETE", path: path + "/" + id, bearer: intruder}); res.status != 404 {
					t.Errorf("delete %s: %d %s", id, res.status, res.raw)
				}
			}
			if names, _, _ := s.listLabels(path, owner, ""); len(names) != 1 || names[0] != "Private" {
				t.Errorf("the owner now has %v", names)
			}
		})
	}
}

func TestLabelInputIsValidated(t *testing.T) {
	s := newServer(t)
	for _, path := range labelPaths {
		t.Run(path, func(t *testing.T) {
			s.t = t
			token := s.userToken()
			existing := s.newLabel(path, token, strings.Repeat("ก", 50))

			for name, want := range map[string]string{
				"":                      "This field is required",
				"   ":                   "This field is required",
				strings.Repeat("a", 51): "This value is too long",
				"a\x00b":                "This value is not valid",
			} {
				for method, target := range map[string]string{"POST": path, "PUT": path + "/" + existing.ID} {
					res, _ := s.writeLabel(method, target, token, name)
					if res.status != 400 || res.Code != "VALIDATION_ERROR" || len(res.Errors) != 1 ||
						res.Errors[0].Field != "name" || res.Errors[0].Message != want {
						t.Errorf("%s %q: %d %s", method, name, res.status, res.raw)
					}
				}
			}
			// The owner cannot be chosen.
			res := s.do(call{method: "POST", path: path, bearer: token, body: `{"name":"x","userId":"y"}`})
			if res.status != 400 {
				t.Errorf("userId in the body: %d %s", res.status, res.raw)
			}
			if _, _, res := s.listLabels(path, token, "?pageSize=101"); res.status != 400 {
				t.Errorf("pageSize 101: %d %s", res.status, res.raw)
			}
		})
	}
}

func TestLabelRoutesNeedAnActiveUser(t *testing.T) {
	s := newServer(t)
	for _, path := range labelPaths {
		t.Run(path, func(t *testing.T) {
			s.t = t
			email, password := s.seedAdmin()
			token := s.login(email, password).Data.AccessToken
			mine := s.newLabel(path, token, "Kept")
			calls := []call{
				{method: "GET", path: path},
				{method: "POST", path: path, body: `{"name":"New"}`},
				{method: "PUT", path: path + "/" + mine.ID, body: `{"name":"New"}`},
				{method: "DELETE", path: path + "/" + mine.ID},
			}
			for _, c := range calls {
				if res := s.do(c); res.status != 401 {
					t.Errorf("%s without a token: %d %s", c.method, res.status, res.raw)
				}
			}
			// The access token is still valid, but the database is what counts.
			s.deactivate(email)
			for _, c := range calls {
				c.bearer = token
				if res := s.do(c); res.status != 401 {
					t.Errorf("%s deactivated: %d %s", c.method, res.status, res.raw)
				}
			}
		})
	}
}
