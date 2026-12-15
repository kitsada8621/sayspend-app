//go:build integration

package http_test

import (
	"encoding/json"
	"strings"
	"testing"
)

func (s *server) updateMe(bearer, body string) reply {
	s.t.Helper()
	return s.do(call{method: "PUT", path: "/me", bearer: bearer, body: body})
}

func displayNameBody(t *testing.T, name any) string {
	t.Helper()
	body, err := json.Marshal(map[string]any{"displayName": name})
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestAUserWithoutADisplayNameHasNoneInTheProfile(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	token := s.login(email, password).Data.AccessToken

	res := s.do(call{method: "GET", path: "/me", bearer: token})

	if res.status != 200 || strings.Contains(res.raw, "displayName") {
		t.Errorf("got %d %s", res.status, res.raw)
	}
}

func TestSettingTheDisplayNameTrimsItAndShowsItEverywhere(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	login := s.login(email, password)

	res := s.updateMe(login.Data.AccessToken, displayNameBody(t, "  Aof  "))

	if res.status != 200 || res.Data.DisplayName != "Aof" || res.Data.Email != email {
		t.Fatalf("got %d %s", res.status, res.raw)
	}
	if me := s.do(call{method: "GET", path: "/me", bearer: login.Data.AccessToken}); me.Data.DisplayName != "Aof" {
		t.Errorf("me = %s", me.raw)
	}
	if again := s.login(email, password); again.Data.User.DisplayName != "Aof" {
		t.Errorf("login = %s", again.raw)
	}
	if refreshed := s.refresh(login.cookie.Value); refreshed.Data.User.DisplayName != "Aof" {
		t.Errorf("refresh = %s", refreshed.raw)
	}
}

func TestTheDisplayNameIsClearedByNullOrAnEmptyString(t *testing.T) {
	for name, cleared := range map[string]any{"null": nil, "an empty string": ""} {
		t.Run(name, func(t *testing.T) {
			s := newServer(t)
			email, password := s.seedAdmin()
			token := s.login(email, password).Data.AccessToken
			s.updateMe(token, displayNameBody(t, "Aof"))

			res := s.updateMe(token, displayNameBody(t, cleared))

			if res.status != 200 || strings.Contains(res.raw, "displayName") {
				t.Errorf("got %d %s", res.status, res.raw)
			}
			if me := s.do(call{method: "GET", path: "/me", bearer: token}); strings.Contains(me.raw, "displayName") {
				t.Errorf("me = %s", me.raw)
			}
		})
	}
}

func TestADisplayNameOf100CharactersIsAccepted(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	token := s.login(email, password).Data.AccessToken
	name := strings.Repeat("ก", 100)

	if res := s.updateMe(token, displayNameBody(t, " "+name+" ")); res.status != 200 || res.Data.DisplayName != name {
		t.Errorf("got %d %s", res.status, res.raw)
	}
}

func TestAnInvalidDisplayNameIsRefusedAndKeepsTheOldOne(t *testing.T) {
	cases := map[string]struct {
		body string
		rule string
	}{
		"more than 100 characters": {`{"displayName":"` + strings.Repeat("a", 101) + `"}`, "This value is too long"},
		"only spaces":              {`{"displayName":"   "}`, "This field is required"},
		"missing":                  {`{}`, "This field is required"},
		"not a string":             {`{"displayName":5}`, ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			s := newServer(t)
			email, password := s.seedAdmin()
			token := s.login(email, password).Data.AccessToken
			s.updateMe(token, displayNameBody(t, "Aof"))

			res := s.updateMe(token, c.body)

			if res.status != 400 {
				t.Fatalf("got %d %s", res.status, res.raw)
			}
			if c.rule != "" && (res.Code != "VALIDATION_ERROR" || len(res.Errors) != 1 || res.Errors[0].Field != "displayName" || res.Errors[0].Message != c.rule) {
				t.Errorf("got %s", res.raw)
			}
			if me := s.do(call{method: "GET", path: "/me", bearer: token}); me.Data.DisplayName != "Aof" {
				t.Errorf("the name changed: %s", me.raw)
			}
		})
	}
}

func TestADisplayNameCannotChangeTheEmailOrAnotherUser(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	other, otherPassword := s.seedAdmin()
	token := s.login(email, password).Data.AccessToken
	otherToken := s.login(other, otherPassword).Data.AccessToken

	if res := s.updateMe(token, `{"displayName":"Aof","email":"x@example.com"}`); res.status != 400 {
		t.Errorf("an unknown field: got %d %s", res.status, res.raw)
	}
	s.updateMe(token, displayNameBody(t, "Aof"))

	if me := s.do(call{method: "GET", path: "/me", bearer: otherToken}); strings.Contains(me.raw, "displayName") {
		t.Errorf("another User got the name: %s", me.raw)
	}
}

func TestADeactivatedUserCannotSetADisplayName(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	token := s.login(email, password).Data.AccessToken
	s.deactivate(email)

	if res := s.updateMe(token, displayNameBody(t, "Aof")); res.status != 401 {
		t.Errorf("got %d %s", res.status, res.raw)
	}
}

func TestUpdatingTheProfileNeedsALogin(t *testing.T) {
	s := newServer(t)

	if res := s.updateMe("", displayNameBody(t, "Aof")); res.status != 401 {
		t.Errorf("got %d %s", res.status, res.raw)
	}
}
