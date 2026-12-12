//go:build integration

package http_test

import (
	"encoding/json"
	"strings"
	"testing"
)

func (s *server) changePassword(bearer, current, next string) reply {
	s.t.Helper()
	body, err := json.Marshal(map[string]string{"currentPassword": current, "newPassword": next})
	if err != nil {
		s.t.Fatal(err)
	}
	return s.do(call{method: "PUT", path: "/me/password", bearer: bearer, body: string(body)})
}

func TestChangingThePasswordReplacesTheOldOne(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	token := s.login(email, password).Data.AccessToken

	res := s.changePassword(token, password, "a-new-password")

	if res.status != 200 || res.Code != "SUCCESS" {
		t.Fatalf("got %d %s", res.status, res.raw)
	}
	if old := s.login(email, password); old.status != 401 {
		t.Errorf("the old password still works: %d %s", old.status, old.raw)
	}
	if fresh := s.login(email, "a-new-password"); fresh.status != 200 {
		t.Errorf("the new password fails: %d %s", fresh.status, fresh.raw)
	}
}

func TestChangingThePasswordEndsOtherSessions(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	here := s.login(email, password)
	elsewhere := s.login(email, password).cookie.Value
	other, otherPassword := s.seedAdmin()
	stranger := s.login(other, otherPassword).cookie.Value

	res := s.changePassword(here.Data.AccessToken, password, "a-new-password")

	if res.cookie == nil || res.cookie.Value == "" || !res.cookie.HttpOnly || res.cookie.Path != "/api/v1/auth" {
		t.Fatalf("this browser got no new session: %+v %s", res.cookie, res.raw)
	}
	for name, old := range map[string]string{"this browser's old token": here.cookie.Value, "another device": elsewhere} {
		if r := s.refresh(old); r.status != 401 {
			t.Errorf("%s survived: %d %s", name, r.status, r.raw)
		}
	}
	if r := s.refresh(res.cookie.Value); r.status != 200 {
		t.Errorf("the new session fails: %d %s", r.status, r.raw)
	}
	if r := s.refresh(stranger); r.status != 200 {
		t.Errorf("another User was logged out: %d %s", r.status, r.raw)
	}
}

func TestALoginOvertakenByAPasswordChangeIsRefused(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	token := s.login(email, password).Data.AccessToken
	s.afterFindByEmail = func() {
		if res := s.changePassword(token, password, "a-new-password"); res.status != 200 {
			t.Errorf("change: %d %s", res.status, res.raw)
		}
	}

	res := s.login(email, password)

	if res.status != 401 || res.cookie != nil {
		t.Errorf("the old password got a session: %d %s", res.status, res.raw)
	}
}

func TestChangePasswordRefusals(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	session := s.login(email, password)
	token := session.Data.AccessToken

	for name, c := range map[string]struct {
		current, next, field, message string
	}{
		"wrong current":   {password + "x", "a-new-password", "currentPassword", "The current password is incorrect"},
		"missing current": {"", "a-new-password", "currentPassword", "This field is required"},
		"missing new":     {password, "", "newPassword", "This field is required"},
		"short new":       {password, "1234567", "newPassword", "The password must be at least 8 characters"},
		"long new":        {password, strings.Repeat("a", 129), "newPassword", "This value is too long"},
	} {
		res := s.changePassword(token, c.current, c.next)
		if res.status != 400 || res.Code != "VALIDATION_ERROR" || len(res.Errors) != 1 ||
			res.Errors[0].Field != c.field || res.Errors[0].Message != c.message {
			t.Errorf("%s: got %d %s", name, res.status, res.raw)
		}
	}
	if res := s.changePassword("", password, "a-new-password"); res.status != 401 {
		t.Errorf("no token: got %d %s", res.status, res.raw)
	}
	// Nothing was changed, and no session ended.
	if res := s.refresh(session.cookie.Value); res.status != 200 {
		t.Errorf("the session ended: %d %s", res.status, res.raw)
	}
	if res := s.login(email, password); res.status != 200 {
		t.Errorf("the password changed: %d %s", res.status, res.raw)
	}
}

func TestChangePasswordMessagesAreThaiByDefault(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	token := s.login(email, password).Data.AccessToken

	res := s.do(call{method: "PUT", path: "/me/password", bearer: token, language: "th",
		body: `{"currentPassword":"not-the-password","newPassword":"short"}`})
	if len(res.Errors) != 1 || res.Errors[0].Message != "รหัสผ่านต้องมีอย่างน้อย 8 ตัวอักษร" {
		t.Errorf("got %d %s", res.status, res.raw)
	}
	res = s.do(call{method: "PUT", path: "/me/password", bearer: token, language: "th",
		body: `{"currentPassword":"not-the-password","newPassword":"long-enough"}`})
	if len(res.Errors) != 1 || res.Errors[0].Message != "รหัสผ่านปัจจุบันไม่ถูกต้อง" {
		t.Errorf("got %d %s", res.status, res.raw)
	}
}

func TestWrongCurrentPasswordsLockPasswordChangesOut(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	token := s.login(email, password).Data.AccessToken

	for i := range 5 {
		if res := s.changePassword(token, "wrong-password", "a-new-password"); res.status != 400 {
			t.Fatalf("attempt %d: got %d %s", i+1, res.status, res.raw)
		}
	}

	locked := s.changePassword(token, password, "a-new-password")
	if locked.status != 429 || locked.Code != "RATE_LIMITED" || locked.retryAfter != "900" {
		t.Errorf("got %d retry-after=%q %s", locked.status, locked.retryAfter, locked.raw)
	}
	logs := s.logs.String()
	for _, want := range []string{`"event":"passwordChangeFailed"`, `"event":"passwordChangeLockedOut"`} {
		if !strings.Contains(logs, want) {
			t.Errorf("no log with %s", want)
		}
	}
	for _, secret := range []string{password, "wrong-password", "a-new-password"} {
		if strings.Contains(logs, secret) {
			t.Error("logs contain a password")
		}
	}
}
