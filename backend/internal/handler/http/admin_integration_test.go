//go:build integration

package http_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"maps"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/kitsada8621/sayspend-app/internal/infrastructure/postgres"
)

// newAdminServer runs on a database of its own, so that a test knows every User and Admin in it.
func newAdminServer(t *testing.T, options ...serverOption) *server {
	t.Helper()
	ctx := context.Background()
	shared := os.Getenv("DATABASE_URL")
	pool, err := postgres.Open(ctx, shared)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	// rand.Text is letters and digits only, so it is safe in a statement.
	name := "test_" + strings.ToLower(rand.Text())
	if _, err := pool.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	// Cleanups run last first: the server's pool is closed before the drop.
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Error(err)
		}
	})
	own, err := url.Parse(shared)
	if err != nil {
		t.Fatal("DATABASE_URL is not a URL")
	}
	own.Path = "/" + name
	return newServerOn(t, own.String(), options...)
}

// admin seeds an Admin and logs them in.
func (s *server) admin() (token, id, email, password string) {
	s.t.Helper()
	email, password = s.seedAdmin()
	res := s.login(email, password)
	return res.Data.AccessToken, res.Data.User.ID, email, password
}

type userPage struct {
	Data []map[string]any `json:"data"`
	Meta struct {
		Page       int `json:"page"`
		PageSize   int `json:"pageSize"`
		TotalItems int `json:"totalItems"`
		TotalPages int `json:"totalPages"`
	} `json:"meta"`
}

func (s *server) listUsers(bearer, query string) (reply, userPage) {
	s.t.Helper()
	res := s.do(call{method: "GET", path: "/admin/users" + query, bearer: bearer})
	var page userPage
	if res.status == 200 {
		if err := json.Unmarshal([]byte(res.raw), &page); err != nil {
			s.t.Fatal(err)
		}
	}
	return res, page
}

// assertFields fails when object has any field but want, which is sorted.
func assertFields(t *testing.T, object map[string]any, want ...string) {
	t.Helper()
	if got := slices.Sorted(maps.Keys(object)); !slices.Equal(got, want) {
		t.Errorf("the object has the fields %v, want %v", got, want)
	}
}

// assertUserShape fails when a User carries anything but its account fields.
func assertUserShape(t *testing.T, user map[string]any) {
	t.Helper()
	assertFields(t, user, "createdAt", "email", "id", "role", "status")
}

// dataOf is the data object of a reply.
func dataOf(t *testing.T, res reply) map[string]any {
	t.Helper()
	var body struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal([]byte(res.raw), &body); err != nil {
		t.Fatal(err)
	}
	return body.Data
}

func TestAdminListsUsersInPages(t *testing.T) {
	s := newAdminServer(t)
	token, _, first, _ := s.admin()
	second, _ := s.seedAdmin()
	third, _ := s.seedAdmin()
	s.deactivate(third)

	res, page := s.listUsers(token, "")
	if res.status != 200 || res.Code != "SUCCESS" || len(page.Data) != 3 {
		t.Fatalf("got %d %s", res.status, res.raw)
	}
	for i, email := range []string{first, second, third} {
		assertUserShape(t, page.Data[i])
		if page.Data[i]["email"] != email {
			t.Errorf("row %d is %v, want %s", i, page.Data[i]["email"], email)
		}
	}
	if m := page.Meta; m.Page != 1 || m.PageSize != 20 || m.TotalItems != 3 || m.TotalPages != 1 {
		t.Errorf("meta = %+v", m)
	}

	_, page = s.listUsers(token, "?page=2&pageSize=2")
	if len(page.Data) != 1 || page.Data[0]["email"] != third || page.Meta.TotalPages != 2 {
		t.Errorf("second page = %+v", page)
	}
	_, page = s.listUsers(token, "?status=deactivated")
	if len(page.Data) != 1 || page.Data[0]["email"] != third || page.Meta.TotalItems != 1 {
		t.Errorf("deactivated = %+v", page)
	}
	res, _ = s.listUsers(token, "?page=9")
	if !strings.Contains(res.raw, `"data":[]`) {
		t.Errorf("an empty page = %s", res.raw)
	}
}

func TestUserListRefusesBadQueries(t *testing.T) {
	s := newAdminServer(t)
	token, _, _, _ := s.admin()

	for query, field := range map[string]string{
		"?page=0": "page", "?page=x": "page", "?page=9999999999999999999": "page",
		"?pageSize=101": "pageSize", "?pageSize=0": "pageSize", "?status=gone": "status",
	} {
		res, _ := s.listUsers(token, query)
		if res.status != 400 || res.Code != "VALIDATION_ERROR" || len(res.Errors) != 1 ||
			res.Errors[0].Field != field || res.Errors[0].Message == "" {
			t.Errorf("%s: got %d %s", query, res.status, res.raw)
		}
	}
}

type created struct {
	Data struct {
		User              map[string]any `json:"user"`
		TemporaryPassword string         `json:"temporaryPassword"`
	} `json:"data"`
}

func (s *server) createUser(bearer, email string) (reply, created) {
	s.t.Helper()
	body, err := json.Marshal(map[string]string{"email": email})
	if err != nil {
		s.t.Fatal(err)
	}
	res := s.do(call{method: "POST", path: "/admin/users", bearer: bearer, body: string(body)})
	var data created
	if res.status == 201 {
		if err := json.Unmarshal([]byte(res.raw), &data); err != nil {
			s.t.Fatal(err)
		}
	}
	return res, data
}

// newUser creates a User through the API and returns their id and Temporary Password.
func (s *server) newUser(bearer, email string) (id, password string) {
	s.t.Helper()
	res, data := s.createUser(bearer, email)
	if res.status != 201 {
		s.t.Fatalf("create: %d %s", res.status, res.raw)
	}
	id, _ = data.Data.User["id"].(string)
	return id, data.Data.TemporaryPassword
}

func (s *server) setStatus(bearer, id, status string) reply {
	s.t.Helper()
	return s.do(call{method: "PUT", path: "/admin/users/" + id + "/status", bearer: bearer, body: `{"status":"` + status + `"}`})
}

func (s *server) deleteUser(bearer, id string) reply {
	s.t.Helper()
	return s.do(call{method: "DELETE", path: "/admin/users/" + id, bearer: bearer})
}

func TestOnlyAdminsReachTheAdminRoutes(t *testing.T) {
	s := newAdminServer(t)
	token, adminID, adminEmail, _ := s.admin()
	_, password := s.newUser(token, "plain@example.com")
	plain := s.login("plain@example.com", password).Data.AccessToken

	for name, c := range map[string]call{
		"list":   {method: "GET", path: "/admin/users"},
		"create": {method: "POST", path: "/admin/users", body: `{"email":"other@example.com"}`},
		"status": {method: "PUT", path: "/admin/users/" + adminID + "/status", body: `{"status":"deactivated"}`},
		"delete": {method: "DELETE", path: "/admin/users/" + adminID},
	} {
		c.bearer = plain
		if res := s.do(c); res.status != 403 || res.Code != "FORBIDDEN" {
			t.Errorf("%s as a User: %d %s", name, res.status, res.raw)
		}
		c.bearer = ""
		if res := s.do(c); res.status != 401 {
			t.Errorf("%s without a token: %d %s", name, res.status, res.raw)
		}
	}

	// The token still says admin, but the database is what counts.
	s.deactivate(adminEmail)
	if res, _ := s.listUsers(token, ""); res.status != 401 {
		t.Errorf("a deactivated Admin: %d %s", res.status, res.raw)
	}
	if !strings.Contains(s.logs.String(), `"event":"accessDenied"`) {
		t.Error("the refusal was not logged")
	}
}

func TestAdminCreatesAUserWithATemporaryPassword(t *testing.T) {
	s := newAdminServer(t)
	token, _, _, _ := s.admin()

	res, data := s.createUser(token, " New.Person@Example.com ")

	if res.status != 201 || res.Code != "CREATED" || res.Message != "Created" {
		t.Fatalf("got %d %s", res.status, res.raw)
	}
	assertFields(t, dataOf(t, res), "temporaryPassword", "user")
	assertUserShape(t, data.Data.User)
	if u := data.Data.User; u["email"] != "new.person@example.com" || u["role"] != "user" || u["status"] != "active" {
		t.Errorf("user = %v", u)
	}
	login := s.login("new.person@example.com", data.Data.TemporaryPassword)
	if login.status != 200 {
		t.Fatalf("the Temporary Password fails: %d %s", login.status, login.raw)
	}
	// Nothing forces a change: the session works as it is.
	if me := s.do(call{method: "GET", path: "/me", bearer: login.Data.AccessToken}); me.status != 200 {
		t.Errorf("me: %d %s", me.status, me.raw)
	}
	if strings.Contains(s.logs.String(), data.Data.TemporaryPassword) {
		t.Error("the Temporary Password was logged")
	}

	res, _ = s.createUser(token, "NEW.PERSON@example.com")
	if res.status != 409 || res.Code != "CONFLICT" {
		t.Errorf("duplicate: %d %s", res.status, res.raw)
	}
	for _, email := range []string{"", "not-an-email", strings.Repeat("a", 250) + "@example.com"} {
		res, _ := s.createUser(token, email)
		if res.status != 400 || len(res.Errors) != 1 || res.Errors[0].Field != "email" {
			t.Errorf("%q: %d %s", email, res.status, res.raw)
		}
	}
	// The role cannot be chosen.
	res = s.do(call{method: "POST", path: "/admin/users", bearer: token, body: `{"email":"x@example.com","role":"admin"}`})
	if res.status != 400 {
		t.Errorf("role in the body: %d %s", res.status, res.raw)
	}
}

func TestDeactivationEndsSessionsAndBlocksLogin(t *testing.T) {
	s := newAdminServer(t)
	token, _, _, _ := s.admin()
	id, password := s.newUser(token, "gone@example.com")
	session := s.login("gone@example.com", password)

	res := s.setStatus(token, id, "deactivated")

	if res.status != 200 || res.Data.Status != "deactivated" || res.Data.ID != id {
		t.Fatalf("got %d %s", res.status, res.raw)
	}
	assertUserShape(t, dataOf(t, res))
	if r := s.login("gone@example.com", password); r.status != 401 {
		t.Errorf("login: %d %s", r.status, r.raw)
	}
	if res := s.setStatus(token, id, "active"); res.status != 200 || res.Data.Status != "active" {
		t.Fatalf("reactivate: %d %s", res.status, res.raw)
	}
	// Revoked for good: coming back does not revive the old session.
	if r := s.refresh(session.cookie.Value); r.status != 401 {
		t.Errorf("the old session survived: %d %s", r.status, r.raw)
	}
	if r := s.login("gone@example.com", password); r.status != 200 {
		t.Errorf("login again: %d %s", r.status, r.raw)
	}
	if !strings.Contains(s.logs.String(), `"event":"userStatusChanged"`) {
		t.Error("the change was not logged")
	}
}

func TestDeletingAUserRemovesThem(t *testing.T) {
	s := newAdminServer(t)
	token, _, _, _ := s.admin()
	id, password := s.newUser(token, "erase@example.com")
	session := s.login("erase@example.com", password)

	res := s.deleteUser(token, id)

	if res.status != 200 || res.Code != "SUCCESS" || strings.Contains(res.raw, `"data"`) {
		t.Fatalf("got %d %s", res.status, res.raw)
	}
	if r := s.login("erase@example.com", password); r.status != 401 {
		t.Errorf("login: %d %s", r.status, r.raw)
	}
	if r := s.refresh(session.cookie.Value); r.status != 401 {
		t.Errorf("refresh: %d %s", r.status, r.raw)
	}
	if _, page := s.listUsers(token, ""); page.Meta.TotalItems != 1 {
		t.Errorf("still listed: %+v", page)
	}
	if res := s.deleteUser(token, id); res.status != 404 || res.Code != "NOT_FOUND" {
		t.Errorf("again: %d %s", res.status, res.raw)
	}
	// The email is free again.
	s.newUser(token, "erase@example.com")
}

func TestUnknownUsersAndBadStatusesAreRefused(t *testing.T) {
	s := newAdminServer(t)
	token, _, _, _ := s.admin()
	id, _ := s.newUser(token, "someone@example.com")

	for _, unknown := range []string{"00000000-0000-0000-0000-000000000000", "not-an-id"} {
		if res := s.deleteUser(token, unknown); res.status != 404 {
			t.Errorf("delete %s: %d %s", unknown, res.status, res.raw)
		}
		if res := s.setStatus(token, unknown, "deactivated"); res.status != 404 {
			t.Errorf("status of %s: %d %s", unknown, res.status, res.raw)
		}
	}
	for _, status := range []string{"", "invited", "gone"} {
		res := s.setStatus(token, id, status)
		if res.status != 400 || len(res.Errors) != 1 || res.Errors[0].Field != "status" {
			t.Errorf("status %q: %d %s", status, res.status, res.raw)
		}
	}
	// Only accepting the Invitation makes an invited User active.
	s.invite("someone@example.com")
	if res := s.setStatus(token, id, "active"); res.status != 422 || res.Code != "BUSINESS_RULE_VIOLATION" {
		t.Errorf("activating an invited User: %d %s", res.status, res.raw)
	}
}

func TestAdminsCannotRemoveThemselves(t *testing.T) {
	s := newAdminServer(t)
	token, id, email, password := s.admin()
	const message = "You cannot delete or deactivate your own account"

	check := func(stage string) {
		t.Helper()
		// Ids are not case sensitive, so another spelling must not get through.
		for _, spelling := range []string{id, strings.ToUpper(id)} {
			for name, res := range map[string]reply{
				"delete":     s.deleteUser(token, spelling),
				"deactivate": s.setStatus(token, spelling, "deactivated"),
			} {
				if res.status != 422 || res.Code != "BUSINESS_RULE_VIOLATION" || res.Message != message {
					t.Errorf("%s: %s: %d %s", stage, name, res.status, res.raw)
				}
			}
		}
		if r := s.login(email, password); r.status != 200 {
			t.Errorf("%s: the Admin is gone: %d %s", stage, r.status, r.raw)
		}
	}
	check("the last Admin")
	s.seedAdmin()
	check("one of two Admins")
}

func TestAdminsCanRemoveOtherAdminsButNotTheLast(t *testing.T) {
	s := newAdminServer(t)
	token, id, _, _ := s.admin()
	other, otherID, _, _ := s.admin()

	if res := s.setStatus(token, otherID, "deactivated"); res.status != 200 {
		t.Fatalf("deactivate: %d %s", res.status, res.raw)
	}
	// Their access token is still valid, but they cannot act against the last Admin.
	if res := s.deleteUser(other, id); res.status != 401 {
		t.Errorf("by a deactivated Admin: %d %s", res.status, res.raw)
	}
	if res := s.deleteUser(token, otherID); res.status != 200 {
		t.Errorf("delete: %d %s", res.status, res.raw)
	}
}

func TestAdminsRemovingEachOtherLeaveOne(t *testing.T) {
	s := newAdminServer(t)
	for range 5 {
		first, firstID, _, _ := s.admin()
		second, secondID, _, _ := s.admin()

		var wait sync.WaitGroup
		results := make([]reply, 2)
		wait.Go(func() { results[0] = s.deleteUser(first, secondID) })
		wait.Go(func() { results[1] = s.deleteUser(second, firstID) })
		wait.Wait()

		if (results[0].status == 200) == (results[1].status == 200) {
			t.Fatalf("want exactly one to succeed: %s / %s", results[0].raw, results[1].raw)
		}
	}
}

func TestALoginOvertakenByADeactivationIsRefused(t *testing.T) {
	s := newAdminServer(t)
	token, _, _, _ := s.admin()
	id, password := s.newUser(token, "racing@example.com")
	s.afterFindByEmail = func() {
		if res := s.setStatus(token, id, "deactivated"); res.status != 200 {
			t.Errorf("deactivate: %d %s", res.status, res.raw)
		}
	}

	res := s.login("racing@example.com", password)

	if res.status != 401 || res.cookie != nil {
		t.Errorf("a deactivated User got a session: %d %s", res.status, res.raw)
	}
}

func TestAdminMessagesAreThaiByDefault(t *testing.T) {
	s := newAdminServer(t)
	token, id, email, _ := s.admin()

	for want, c := range map[string]call{
		"อีเมลนี้ถูกใช้แล้ว":                           {method: "POST", path: "/admin/users", body: `{"email":"` + email + `"}`},
		"คุณไม่สามารถลบหรือปิดใช้งานบัญชีของตัวเองได้": {method: "DELETE", path: "/admin/users/" + id},
		"สร้างสำเร็จ":                                  {method: "POST", path: "/admin/users", body: `{"email":"thai@example.com"}`},
	} {
		c.bearer, c.language = token, "th"
		if res := s.do(c); res.Message != want {
			t.Errorf("%s %s: %s", c.method, c.path, res.raw)
		}
	}
}

func TestDeletingAUserRemovesTheirLabels(t *testing.T) {
	s := newAdminServer(t)
	token, _, _, _ := s.admin()
	id, password := s.newUser(token, "labelled@example.com")
	theirs := s.login("labelled@example.com", password).Data.AccessToken
	s.newLabel("/categories", theirs, "Food")
	s.newLabel("/payment-methods", theirs, "Cash")

	if res := s.deleteUser(token, id); res.status != 200 {
		t.Fatalf("delete: %d %s", res.status, res.raw)
	}
}
