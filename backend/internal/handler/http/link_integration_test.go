//go:build integration

package http_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

type issuedLink struct {
	Link      string    `json:"link"`
	ExpiresAt time.Time `json:"expiresAt"`
	EmailSent bool      `json:"emailSent"`
}

// token is the part of the link that the set-password page sends back to the API.
func (l issuedLink) token(t *testing.T) string {
	t.Helper()
	base, token, found := strings.Cut(l.Link, "#")
	if !found || base != testBaseURL+"/set-password" || len(token) < 32 {
		t.Fatalf("link = %q", l.Link)
	}
	return token
}

func (s *server) invitation(bearer, email string) (reply, issuedLink) {
	s.t.Helper()
	body, err := json.Marshal(map[string]string{"email": email})
	if err != nil {
		s.t.Fatal(err)
	}
	res := s.do(call{method: "POST", path: "/admin/invitations", bearer: bearer, body: string(body)})
	var data struct{ Data issuedLink }
	if res.status == 201 {
		if err := json.Unmarshal([]byte(res.raw), &data); err != nil {
			s.t.Fatal(err)
		}
	}
	return res, data.Data
}

func (s *server) checkLink(token string) reply {
	s.t.Helper()
	return s.do(call{method: "GET", path: "/auth/links/" + token})
}

func (s *server) setPassword(token, password string) reply {
	s.t.Helper()
	body, err := json.Marshal(map[string]string{"password": password})
	if err != nil {
		s.t.Fatal(err)
	}
	return s.do(call{method: "POST", path: "/auth/links/" + token, body: string(body)})
}

func TestAnInvitedPersonSetsAPasswordAndLogsIn(t *testing.T) {
	s := newAdminServer(t)
	admin, _, _, _ := s.admin()

	res, invitation := s.invitation(admin, " New.Person@Example.com ")

	if res.status != 201 || res.Code != "CREATED" {
		t.Fatalf("got %d %s", res.status, res.raw)
	}
	assertFields(t, dataOf(t, res), "emailSent", "expiresAt", "link")
	if invitation.EmailSent {
		t.Error("an email was reported without SMTP")
	}
	if want := s.now.Add(7 * 24 * time.Hour); invitation.ExpiresAt.Sub(want).Abs() > time.Second {
		t.Errorf("expiresAt = %s, want %s", invitation.ExpiresAt, want)
	}
	_, page := s.listUsers(admin, "?status=invited")
	if len(page.Data) != 1 || page.Data[0]["email"] != "new.person@example.com" || page.Data[0]["role"] != "user" {
		t.Errorf("invited = %+v", page.Data)
	}

	token := invitation.token(t)
	info := s.checkLink(token)
	if info.status != 200 {
		t.Fatalf("check: %d %s", info.status, info.raw)
	}
	assertFields(t, dataOf(t, info), "email", "expiresAt", "purpose")
	if data := dataOf(t, info); data["purpose"] != "invitation" || data["email"] != "new.person@example.com" {
		t.Errorf("info = %v", data)
	}

	if res := s.setPassword(token, "chosen-password"); res.status != 200 || res.Code != "SUCCESS" {
		t.Fatalf("set password: %d %s", res.status, res.raw)
	}
	login := s.login("new.person@example.com", "chosen-password")
	if login.status != 200 || login.Data.User.Status != "active" {
		t.Errorf("login: %d %s", login.status, login.raw)
	}
	for _, secret := range []string{token, "chosen-password"} {
		if strings.Contains(s.logs.String(), secret) {
			t.Error("logs contain a token or a password")
		}
	}
}

func assertRefused(t *testing.T, name string, res reply, status int, message string) {
	t.Helper()
	code := map[int]string{404: "NOT_FOUND", 409: "CONFLICT", 422: "BUSINESS_RULE_VIOLATION"}[status]
	if res.status != status || res.Code != code || res.Message != message {
		t.Errorf("%s: got %d %s", name, res.status, res.raw)
	}
}

const (
	linkInvalid = "This link is not valid. Ask your Admin for a new one"
	linkExpired = "This link has expired. Ask your Admin for a new one"
	linkUsed    = "This link has already been used. Ask your Admin for a new one"
)

func TestALinkWorksOnce(t *testing.T) {
	s := newAdminServer(t)
	admin, _, _, _ := s.admin()
	_, invitation := s.invitation(admin, "once@example.com")
	token := invitation.token(t)
	s.setPassword(token, "first-password")

	assertRefused(t, "check", s.checkLink(token), 422, linkUsed)
	assertRefused(t, "second use", s.setPassword(token, "second-password"), 422, linkUsed)
	if res := s.login("once@example.com", "first-password"); res.status != 200 {
		t.Errorf("the first password: %d %s", res.status, res.raw)
	}
}

func TestOnlyOneOfTwoSimultaneousUsesSucceeds(t *testing.T) {
	s := newAdminServer(t)
	admin, _, _, _ := s.admin()
	_, invitation := s.invitation(admin, "twice@example.com")
	token := invitation.token(t)

	var wait sync.WaitGroup
	results := make([]reply, 2)
	wait.Go(func() { results[0] = s.setPassword(token, "password-number-1") })
	wait.Go(func() { results[1] = s.setPassword(token, "password-number-2") })
	wait.Wait()

	if (results[0].status == 200) == (results[1].status == 200) {
		t.Fatalf("want exactly one to succeed: %s / %s", results[0].raw, results[1].raw)
	}
}

func TestALinkExpires(t *testing.T) {
	s := newAdminServer(t)
	admin, _, _, _ := s.admin()
	_, invitation := s.invitation(admin, "late@example.com")
	token := invitation.token(t)

	s.now = s.now.Add(7*24*time.Hour - time.Minute)
	if res := s.checkLink(token); res.status != 200 {
		t.Fatalf("before expiry: %d %s", res.status, res.raw)
	}
	s.now = s.now.Add(time.Minute)
	assertRefused(t, "check", s.checkLink(token), 422, linkExpired)
	assertRefused(t, "use", s.setPassword(token, "too-late-password"), 422, linkExpired)
}

func TestInvitingAgainReplacesTheOlderLink(t *testing.T) {
	s := newAdminServer(t)
	admin, _, _, _ := s.admin()
	_, first := s.invitation(admin, "again@example.com")

	res, second := s.invitation(admin, "AGAIN@example.com")

	if res.status != 201 {
		t.Fatalf("got %d %s", res.status, res.raw)
	}
	assertRefused(t, "the old link", s.checkLink(first.token(t)), 404, linkInvalid)
	assertRefused(t, "using the old link", s.setPassword(first.token(t), "some-password"), 404, linkInvalid)
	if res := s.setPassword(second.token(t), "some-password"); res.status != 200 {
		t.Errorf("the new link: %d %s", res.status, res.raw)
	}
	if _, page := s.listUsers(admin, ""); page.Meta.TotalItems != 2 {
		t.Errorf("want one Admin and one User: %+v", page)
	}
}

func TestOnlyNewOrInvitedEmailsCanBeInvited(t *testing.T) {
	s := newAdminServer(t)
	admin, _, adminEmail, _ := s.admin()
	id, _ := s.newUser(admin, "member@example.com")

	res, _ := s.invitation(admin, "member@example.com")
	assertRefused(t, "active", res, 409, "This email is already in use")
	s.setStatus(admin, id, "deactivated")
	res, _ = s.invitation(admin, "member@example.com")
	assertRefused(t, "deactivated", res, 409, "This email is already in use")
	res, _ = s.invitation(admin, adminEmail)
	assertRefused(t, "own email", res, 409, "This email is already in use")

	for _, email := range []string{"", "not-an-email"} {
		if res, _ := s.invitation(admin, email); res.status != 400 || len(res.Errors) != 1 || res.Errors[0].Field != "email" {
			t.Errorf("%q: %d %s", email, res.status, res.raw)
		}
	}
}

func TestAnInvitedUserCannotLogInAndCanBeDeleted(t *testing.T) {
	s := newAdminServer(t)
	admin, _, _, _ := s.admin()
	_, invitation := s.invitation(admin, "pending@example.com")
	if res := s.login("pending@example.com", "any-password"); res.status != 401 {
		t.Errorf("login: %d %s", res.status, res.raw)
	}
	_, page := s.listUsers(admin, "?status=invited")
	id, _ := page.Data[0]["id"].(string)

	if res := s.deleteUser(admin, id); res.status != 200 {
		t.Fatalf("delete: %d %s", res.status, res.raw)
	}
	assertRefused(t, "the link", s.checkLink(invitation.token(t)), 404, linkInvalid)
}

func TestSettingAPasswordValidatesInput(t *testing.T) {
	s := newAdminServer(t)
	admin, _, _, _ := s.admin()
	_, invitation := s.invitation(admin, "short@example.com")
	token := invitation.token(t)

	res := s.setPassword(token, "short")
	if res.status != 400 || len(res.Errors) != 1 || res.Errors[0].Field != "password" {
		t.Errorf("short: %d %s", res.status, res.raw)
	}
	if res := s.checkLink(token); res.status != 200 {
		t.Errorf("a refused password used up the link: %d %s", res.status, res.raw)
	}
	for name, unknown := range map[string]string{"unknown": strings.Repeat("A", 52), "too short": "x", "too long": strings.Repeat("A", 300)} {
		assertRefused(t, name, s.checkLink(unknown), 404, linkInvalid)
		assertRefused(t, name, s.setPassword(unknown, "long-enough-password"), 404, linkInvalid)
	}
	res = s.do(call{method: "GET", path: "/auth/links/" + strings.Repeat("A", 52), language: "th"})
	if res.Message != "ลิงก์นี้ใช้ไม่ได้ กรุณาขอลิงก์ใหม่จากผู้ดูแล" {
		t.Errorf("Thai: %s", res.raw)
	}
}

func TestOnlyAdminsIssueLinks(t *testing.T) {
	s := newAdminServer(t)
	admin, adminID, _, _ := s.admin()
	_, password := s.newUser(admin, "plain@example.com")
	plain := s.login("plain@example.com", password).Data.AccessToken

	for name, c := range map[string]call{
		"invite": {method: "POST", path: "/admin/invitations", body: `{"email":"other@example.com"}`},
		"reset":  {method: "POST", path: "/admin/users/" + adminID + "/password-reset", body: `{"method":"link"}`},
	} {
		c.bearer = plain
		if res := s.do(c); res.status != 403 {
			t.Errorf("%s as a User: %d %s", name, res.status, res.raw)
		}
		c.bearer = ""
		if res := s.do(c); res.status != 401 {
			t.Errorf("%s without a token: %d %s", name, res.status, res.raw)
		}
	}
}

type passwordReset struct {
	Method            string `json:"method"`
	TemporaryPassword string `json:"temporaryPassword"`
	issuedLink
}

func (s *server) resetPassword(bearer, id, method string) (reply, passwordReset) {
	s.t.Helper()
	res := s.do(call{method: "POST", path: "/admin/users/" + id + "/password-reset", bearer: bearer, body: `{"method":"` + method + `"}`})
	var data struct{ Data passwordReset }
	if res.status == 200 {
		if err := json.Unmarshal([]byte(res.raw), &data); err != nil {
			s.t.Fatal(err)
		}
	}
	return res, data.Data
}

func TestATemporaryPasswordReplacesThePasswordAtOnce(t *testing.T) {
	s := newAdminServer(t)
	admin, _, _, _ := s.admin()
	id, old := s.newUser(admin, "forgot@example.com")
	session := s.login("forgot@example.com", old)
	_, earlier := s.resetPassword(admin, id, "link")

	res, reset := s.resetPassword(admin, id, "temporaryPassword")

	if res.status != 200 || res.Code != "SUCCESS" {
		t.Fatalf("got %d %s", res.status, res.raw)
	}
	assertFields(t, dataOf(t, res), "method", "temporaryPassword")
	if r := s.login("forgot@example.com", old); r.status != 401 {
		t.Errorf("the old password: %d %s", r.status, r.raw)
	}
	if r := s.refresh(session.cookie.Value); r.status != 401 {
		t.Errorf("the old session: %d %s", r.status, r.raw)
	}
	if r := s.login("forgot@example.com", reset.TemporaryPassword); r.status != 200 {
		t.Errorf("the Temporary Password: %d %s", r.status, r.raw)
	}
	assertRefused(t, "an earlier Reset Link", s.checkLink(earlier.token(t)), 404, linkInvalid)
	if strings.Contains(s.logs.String(), reset.TemporaryPassword) {
		t.Error("the Temporary Password was logged")
	}
}

func TestAResetLinkLetsTheUserChooseAPassword(t *testing.T) {
	s := newAdminServer(t)
	admin, _, _, _ := s.admin()
	id, old := s.newUser(admin, "reset@example.com")
	session := s.login("reset@example.com", old)

	res, reset := s.resetPassword(admin, id, "link")

	if res.status != 200 {
		t.Fatalf("got %d %s", res.status, res.raw)
	}
	assertFields(t, dataOf(t, res), "emailSent", "expiresAt", "link", "method")
	if want := s.now.Add(24 * time.Hour); reset.ExpiresAt.Sub(want).Abs() > time.Second {
		t.Errorf("expiresAt = %s, want %s", reset.ExpiresAt, want)
	}
	if r := s.login("reset@example.com", old); r.status != 200 {
		t.Errorf("issuing a link changed the password: %d %s", r.status, r.raw)
	}
	if info := s.checkLink(reset.token(t)); dataOf(t, info)["purpose"] != "passwordReset" {
		t.Errorf("info: %s", info.raw)
	}
	if r := s.setPassword(reset.token(t), "brand-new-password"); r.status != 200 {
		t.Fatalf("set: %d %s", r.status, r.raw)
	}
	if r := s.refresh(session.cookie.Value); r.status != 401 {
		t.Errorf("the old session: %d %s", r.status, r.raw)
	}
	if r := s.login("reset@example.com", "brand-new-password"); r.status != 200 {
		t.Errorf("the new password: %d %s", r.status, r.raw)
	}
}

func TestANewResetLinkReplacesTheOlderOne(t *testing.T) {
	s := newAdminServer(t)
	admin, _, _, _ := s.admin()
	id, _ := s.newUser(admin, "newer@example.com")
	_, first := s.resetPassword(admin, id, "link")

	_, second := s.resetPassword(admin, id, "link")

	assertRefused(t, "the old link", s.checkLink(first.token(t)), 404, linkInvalid)
	if res := s.checkLink(second.token(t)); res.status != 200 {
		t.Errorf("the new link: %d %s", res.status, res.raw)
	}
}

func TestAResetLinkExpires(t *testing.T) {
	s := newAdminServer(t)
	admin, _, _, _ := s.admin()
	id, _ := s.newUser(admin, "day@example.com")
	_, reset := s.resetPassword(admin, id, "link")

	s.now = s.now.Add(24 * time.Hour)

	assertRefused(t, "check", s.checkLink(reset.token(t)), 422, linkExpired)
}

func TestResetLinksEndWhenTheyShould(t *testing.T) {
	s := newAdminServer(t)
	admin, _, _, _ := s.admin()

	id, password := s.newUser(admin, "changed@example.com")
	_, reset := s.resetPassword(admin, id, "link")
	bearer := s.login("changed@example.com", password).Data.AccessToken
	if res := s.changePassword(bearer, password, "my-own-password"); res.status != 200 {
		t.Fatalf("change: %d %s", res.status, res.raw)
	}
	assertRefused(t, "after a password change", s.checkLink(reset.token(t)), 404, linkInvalid)

	_, reset = s.resetPassword(admin, id, "link")
	s.setStatus(admin, id, "deactivated")
	s.setStatus(admin, id, "active")
	assertRefused(t, "after a deactivation", s.checkLink(reset.token(t)), 404, linkInvalid)
}

func TestPasswordResetRefusals(t *testing.T) {
	s := newAdminServer(t)
	admin, adminID, _, _ := s.admin()
	id, _ := s.newUser(admin, "target@example.com")
	s.invitation(admin, "waiting@example.com")
	_, page := s.listUsers(admin, "?status=invited")
	invitedID, _ := page.Data[0]["id"].(string)
	s.setStatus(admin, id, "deactivated")

	for _, method := range []string{"temporaryPassword", "link"} {
		res, _ := s.resetPassword(admin, id, method)
		assertRefused(t, "deactivated "+method, res, 422, "This action is not allowed")
		res, _ = s.resetPassword(admin, invitedID, method)
		assertRefused(t, "invited "+method, res, 422, "This action is not allowed")
		res, _ = s.resetPassword(admin, adminID, method)
		assertRefused(t, "own "+method, res, 422, "Change your own password from the profile menu")
		res, _ = s.resetPassword(admin, "00000000-0000-0000-0000-000000000000", method)
		assertRefused(t, "unknown "+method, res, 404, "The requested resource was not found")
	}
	for _, method := range []string{"", "sms"} {
		res, _ := s.resetPassword(admin, id, method)
		if res.status != 400 || len(res.Errors) != 1 || res.Errors[0].Field != "method" {
			t.Errorf("method %q: %d %s", method, res.status, res.raw)
		}
	}
}

type mail struct{ to, subject, body string }

// fakeMailer stands in for SMTP.
type fakeMailer struct {
	sent []mail
	err  error
}

func (m *fakeMailer) Send(_ context.Context, to, subject, body string) error {
	if m.err != nil {
		return m.err
	}
	m.sent = append(m.sent, mail{to, subject, body})
	return nil
}

func TestLinksAreEmailedWhenSMTPIsOn(t *testing.T) {
	mailer := &fakeMailer{}
	s := newAdminServer(t, withMailer(mailer))
	admin, _, _, _ := s.admin()

	res := s.do(call{method: "POST", path: "/admin/invitations", bearer: admin, language: "th", body: `{"email":"mail@example.com"}`})
	var invitation struct{ Data issuedLink }
	if err := json.Unmarshal([]byte(res.raw), &invitation); err != nil {
		t.Fatal(err)
	}
	if !invitation.Data.EmailSent || len(mailer.sent) != 1 {
		t.Fatalf("sent %d: %s", len(mailer.sent), res.raw)
	}
	sent := mailer.sent[0]
	if sent.to != "mail@example.com" || sent.subject != "คำเชิญใช้งาน SaySpend" || !strings.Contains(sent.body, invitation.Data.Link) {
		t.Errorf("mail = %+v", sent)
	}

	id, _ := s.newUser(admin, "member@example.com")
	_, reset := s.resetPassword(admin, id, "link")
	if !reset.EmailSent || len(mailer.sent) != 2 {
		t.Fatalf("reset: %+v", reset)
	}
	sent = mailer.sent[1]
	if sent.to != "member@example.com" || sent.subject != "Set a new SaySpend password" || !strings.Contains(sent.body, reset.Link) {
		t.Errorf("mail = %+v", sent)
	}
	if _, temporary := s.resetPassword(admin, id, "temporaryPassword"); temporary.TemporaryPassword == "" || len(mailer.sent) != 2 {
		t.Error("a Temporary Password was emailed")
	}
}

func TestAFailedEmailStillReturnsAWorkingLink(t *testing.T) {
	s := newAdminServer(t, withMailer(&fakeMailer{err: errors.New("connection refused")}))
	admin, _, _, _ := s.admin()

	res, invitation := s.invitation(admin, "unreached@example.com")

	if res.status != 201 || invitation.EmailSent {
		t.Fatalf("got %d %s", res.status, res.raw)
	}
	if r := s.checkLink(invitation.token(t)); r.status != 200 {
		t.Errorf("check: %d %s", r.status, r.raw)
	}
	logs := s.logs.String()
	if !strings.Contains(logs, "email not sent") || strings.Contains(logs, "unreached@example.com") || strings.Contains(logs, invitation.token(t)) {
		t.Error("the failure must be logged without the address or the token")
	}
}
