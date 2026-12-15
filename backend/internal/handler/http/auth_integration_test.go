//go:build integration

package http_test

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
	apihttp "github.com/kitsada8621/sayspend-app/internal/handler/http"
	llmclient "github.com/kitsada8621/sayspend-app/internal/infrastructure/llm"
	"github.com/kitsada8621/sayspend-app/internal/infrastructure/postgres"
	"github.com/kitsada8621/sayspend-app/internal/infrastructure/security"
	"github.com/kitsada8621/sayspend-app/internal/usecase/auth"
	"github.com/kitsada8621/sayspend-app/internal/usecase/chat"
	"github.com/kitsada8621/sayspend-app/internal/usecase/consent"
	"github.com/kitsada8621/sayspend-app/internal/usecase/expense"
	"github.com/kitsada8621/sayspend-app/internal/usecase/fixedcost"
	"github.com/kitsada8621/sayspend-app/internal/usecase/income"
	"github.com/kitsada8621/sayspend-app/internal/usecase/label"
	"github.com/kitsada8621/sayspend-app/internal/usecase/link"
	"github.com/kitsada8621/sayspend-app/internal/usecase/llm"
	"github.com/kitsada8621/sayspend-app/internal/usecase/month"
	"github.com/kitsada8621/sayspend-app/internal/usecase/proposal"
	"github.com/kitsada8621/sayspend-app/internal/usecase/user"
	"github.com/kitsada8621/sayspend-app/migrations"
)

const testBaseURL = "https://sayspend.example"

// server is the real app on a real database, with a clock the test can move.
type server struct {
	t    *testing.T
	app  *fiber.App
	auth *auth.Service
	logs *strings.Builder
	now  time.Time
	// afterFindByEmail runs once, between a login reading its User and storing its session.
	afterFindByEmail func()
	// deactivate is how a test reaches a state no endpoint can produce yet.
	deactivate func(email string)
	invite     func(email string)
}

func newServer(t *testing.T) *server {
	t.Helper()
	return newServerOn(t, os.Getenv("DATABASE_URL"))
}

type serverOption func(*link.Config)

// withMailer turns email on.
func withMailer(mailer link.Mailer) serverOption {
	return func(config *link.Config) { config.Mailer = mailer }
}

func newServerOn(t *testing.T, databaseURL string, options ...serverOption) *server {
	t.Helper()
	ctx := context.Background()
	pool, err := postgres.Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := postgres.Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatal(err)
	}

	s := &server{t: t, logs: &strings.Builder{}, now: time.Now()}
	now := func() time.Time { return s.now }
	s.auth, err = auth.NewService(
		hookedUsers{postgres.NewUserRepository(pool), s},
		postgres.NewRefreshTokenRepository(pool),
		security.NewArgon2id(),
		security.NewJWT([]byte(rand.Text()+rand.Text()), now),
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	config := link.Config{BaseURL: testBaseURL, InvitationTTL: 7 * 24 * time.Hour, PasswordResetTTL: 24 * time.Hour}
	for _, option := range options {
		option(&config)
	}
	links := link.NewService(postgres.NewLinkRepository(pool), security.NewArgon2id(), now, config)
	clock := valueobject.NewClock(now, time.FixedZone("Asia/Bangkok", 7*60*60))
	consents := consent.NewService(postgres.NewConsentRepository(pool), now)
	keys, err := security.NewAESGCM([]byte(rand.Text())[:16]) // any AES key size does for a test
	if err != nil {
		t.Fatal(err)
	}
	llmSettings := llm.NewService(postgres.NewLLMSettingsRepository(pool), consents, keys, llmclient.NewClient())
	months := month.NewService(postgres.NewIncomeRepository(pool), postgres.NewFixedCostRepository(pool), postgres.NewExpenseRepository(pool), clock)
	expenses := expense.NewService(postgres.NewExpenseRepository(pool), clock)
	incomes := income.NewService(postgres.NewIncomeRepository(pool), clock)
	fixedCosts := fixedcost.NewService(postgres.NewFixedCostRepository(pool), clock)
	categories := label.NewService(postgres.NewCategoryRepository(pool))
	paymentMethods := label.NewService(postgres.NewPaymentMethodRepository(pool))
	proposals := proposal.NewService(postgres.NewProposalRepository(pool), expenses, categories, paymentMethods, fixedCosts, incomes, clock, now)
	conversations := chat.NewService(postgres.NewConversationRepository(pool), llmSettings, llmclient.NewClient(), chat.Readers{
		Months: months, Expenses: expenses, FixedCosts: fixedCosts, Incomes: incomes,
		Categories: categories, PaymentMethods: paymentMethods,
	}, proposals, clock, now)
	s.app = apihttp.NewApp(slog.New(slog.NewJSONHandler(s.logs, nil)), s.auth, user.NewService(postgres.NewUserRepository(pool), security.NewArgon2id()), links,
		categories, paymentMethods, expenses, incomes, fixedCosts,
		months, consents, llmSettings, conversations, proposals)
	s.deactivate = func(email string) {
		if _, err := pool.Exec(ctx, "UPDATE users SET status = 'deactivated' WHERE email = $1", email); err != nil {
			t.Fatal(err)
		}
	}
	s.invite = func(email string) {
		if _, err := pool.Exec(ctx, "UPDATE users SET status = 'invited' WHERE email = $1", email); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

type hookedUsers struct {
	auth.UserRepository
	s *server
}

func (h hookedUsers) FindByEmail(ctx context.Context, email string) (entity.User, bool, error) {
	user, found, err := h.UserRepository.FindByEmail(ctx, email)
	if hook := h.s.afterFindByEmail; hook != nil {
		h.s.afterFindByEmail = nil
		hook()
	}
	return user, found, err
}

// seedAdmin creates an Admin with a unique email and returns its credentials.
func (s *server) seedAdmin() (email, password string) {
	s.t.Helper()
	email, password = strings.ToLower(rand.Text())+"@example.com", rand.Text()
	if _, err := s.auth.SeedAdmin(context.Background(), email, password); err != nil {
		s.t.Fatal(err)
	}
	return email, password
}

type reply struct {
	status     int
	Code       string `json:"code"`
	Message    string `json:"message"`
	raw        string
	cookie     *http.Cookie
	retryAfter string
	Errors     []struct {
		Field   string `json:"field"`
		Message string `json:"message"`
	} `json:"errors"`
	Data struct {
		AccessToken string  `json:"accessToken"`
		ExpiresIn   int     `json:"expiresIn"`
		User        account `json:"user"`
		account
	} `json:"data"`
}

type account struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
	// DisplayName is empty when the field is omitted.
	DisplayName string `json:"displayName"`
}

type call struct {
	method, path, body, bearer, refresh, ip, language string
}

func (s *server) do(c call) reply {
	s.t.Helper()
	req := httptest.NewRequest(c.method, "/api/v1"+c.path, strings.NewReader(c.body))
	req.Header.Set("Accept-Language", cmp.Or(c.language, "en"))
	if c.body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+c.bearer)
	}
	if c.refresh != "" {
		req.AddCookie(&http.Cookie{Name: "refresh_token", Value: c.refresh})
	}
	// Argon2id is slow on purpose, above all under the race detector.
	res, err := s.app.Test(req, fiber.TestConfig{Timeout: 30 * time.Second})
	if err != nil {
		s.t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		s.t.Fatal(err)
	}
	r := reply{status: res.StatusCode, raw: string(raw), retryAfter: res.Header.Get("Retry-After")}
	// A list has an array as data, which leaves Data empty: its tests decode raw themselves.
	var mismatch *json.UnmarshalTypeError
	if err := json.Unmarshal(raw, &r); err != nil && !errors.As(err, &mismatch) {
		s.t.Fatalf("body %q is not an envelope: %v", raw, err)
	}
	for _, cookie := range res.Cookies() {
		if cookie.Name == "refresh_token" {
			r.cookie = cookie
		}
	}
	return r
}

func (s *server) login(email, password string) reply {
	s.t.Helper()
	body, err := json.Marshal(map[string]string{"email": email, "password": password})
	if err != nil {
		s.t.Fatal(err)
	}
	return s.do(call{method: "POST", path: "/auth/login", body: string(body)})
}

func (s *server) refresh(token string) reply {
	s.t.Helper()
	return s.do(call{method: "POST", path: "/auth/refresh", refresh: token})
}

func TestSeededAdminCanLogIn(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()

	res := s.login(strings.ToUpper(email), password)

	if res.status != 200 || res.Code != "SUCCESS" || res.Message != "OK" {
		t.Fatalf("got %d %s", res.status, res.raw)
	}
	if res.Data.AccessToken == "" || res.Data.ExpiresIn != 900 {
		t.Errorf("token data = %s", res.raw)
	}
	if u := res.Data.User; u.Email != email || u.Role != "admin" || u.Status != "active" || u.ID == "" || u.CreatedAt == "" {
		t.Errorf("user = %+v", u)
	}
	c := res.cookie
	if c == nil || c.Value == "" {
		t.Fatal("no refresh cookie")
	}
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/api/v1/auth" || c.MaxAge != 7*24*60*60 {
		t.Errorf("cookie = %+v", c)
	}
	if strings.Contains(res.raw, c.Value) {
		t.Error("the refresh token is in the body")
	}

	me := s.do(call{method: "GET", path: "/me", bearer: res.Data.AccessToken})
	if me.status != 200 || me.Data.Email != email || me.Data.Role != "admin" {
		t.Errorf("me = %d %s", me.status, me.raw)
	}
}

func TestLoginRefusals(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	gone, gonePassword := s.seedAdmin()
	s.deactivate(gone)

	// All three look the same, so a caller cannot find out which emails exist.
	for name, res := range map[string]reply{
		"wrong password":   s.login(email, password+"x"),
		"unknown email":    s.login("nobody-"+email, password),
		"deactivated User": s.login(gone, gonePassword),
	} {
		if res.status != 401 || res.Code != "UNAUTHORIZED" || res.Message != "The email or password is incorrect" || res.cookie != nil {
			t.Errorf("%s: got %d %s", name, res.status, res.raw)
		}
	}
	if logs := s.logs.String(); strings.Contains(logs, password) || strings.Contains(logs, email) {
		t.Error("logs contain a password or an email")
	}
}

func TestLoginValidation(t *testing.T) {
	s := newServer(t)

	res := s.do(call{method: "POST", path: "/auth/login", body: `{"email":"not-an-email","password":""}`})
	if res.status != 400 || res.Code != "VALIDATION_ERROR" || len(res.Errors) != 2 ||
		res.Errors[0].Field != "email" || res.Errors[1].Field != "password" || res.Errors[1].Message != "This field is required" {
		t.Errorf("got %d %s", res.status, res.raw)
	}

	for _, body := range []string{``, `{`, `{"email":"a@b.co","password":"x","role":"admin"}`, `{"email":"a@b.co","password":"x"}{}`} {
		if res := s.do(call{method: "POST", path: "/auth/login", body: body}); res.status != 400 {
			t.Errorf("body %q: got %d %s", body, res.status, res.raw)
		}
	}
}

func TestFailedLoginsLockTheEmailOut(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	other, otherPassword := s.seedAdmin()

	for i := range 5 {
		if res := s.login(email, "wrong-password"); res.status != 401 {
			t.Fatalf("attempt %d: got %d %s", i+1, res.status, res.raw)
		}
	}

	locked := s.login(strings.ToUpper(email), password)
	if locked.status != 429 || locked.Code != "RATE_LIMITED" || locked.retryAfter != "900" || locked.cookie != nil {
		t.Errorf("got %d retry-after=%q %s", locked.status, locked.retryAfter, locked.raw)
	}
	if res := s.login(other, otherPassword); res.status != 200 {
		t.Errorf("another email is locked too: %d %s", res.status, res.raw)
	}

	s.now = s.now.Add(15 * time.Minute)
	if res := s.login(email, password); res.status != 200 {
		t.Errorf("still locked after 15 minutes: %d %s", res.status, res.raw)
	}
}

func TestSuccessfulLoginResetsTheFailureCount(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()

	for range 2 {
		for range 4 {
			s.login(email, "wrong-password")
		}
		if res := s.login(email, password); res.status != 200 {
			t.Fatalf("got %d %s", res.status, res.raw)
		}
	}
}

func TestSeedingTwiceKeepsTheFirstAccount(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()

	created, err := s.auth.SeedAdmin(context.Background(), strings.ToUpper(email), "another-password")
	if err != nil || created {
		t.Fatalf("created = %v, err = %v", created, err)
	}
	if res := s.login(email, password); res.status != 200 {
		t.Errorf("got %d %s", res.status, res.raw)
	}
	if _, err := s.auth.SeedAdmin(context.Background(), "weak@example.com", "short"); err == nil {
		t.Error("a 5 character password was accepted")
	}
}

func TestRoutesRequireAnAccessToken(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	token := s.login(email, password).Data.AccessToken

	for name, c := range map[string]call{
		"no token":             {method: "GET", path: "/me"},
		"garbage token":        {method: "GET", path: "/me", bearer: "garbage"},
		"tampered token":       {method: "GET", path: "/me", bearer: token + "x"},
		"unknown route":        {method: "GET", path: "/expenses"},
		"logout with no token": {method: "POST", path: "/auth/logout"},
	} {
		if res := s.do(c); res.status != 401 || res.Code != "UNAUTHORIZED" {
			t.Errorf("%s: got %d %s", name, res.status, res.raw)
		}
	}

	// 15 minutes plus the allowed clock skew.
	s.now = s.now.Add(15*time.Minute + 31*time.Second)
	if res := s.do(call{method: "GET", path: "/me", bearer: token}); res.status != 401 || res.Code != "TOKEN_EXPIRED" {
		t.Errorf("expired token: got %d %s", res.status, res.raw)
	}
}

func TestDeactivatedUserLosesAccessToTheProfile(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	token := s.login(email, password).Data.AccessToken
	s.deactivate(email)

	if res := s.do(call{method: "GET", path: "/me", bearer: token}); res.status != 401 {
		t.Errorf("got %d %s", res.status, res.raw)
	}
}

func TestRefreshRotatesTheToken(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	first := s.login(email, password).cookie.Value

	res := s.refresh(first)
	if res.status != 200 || res.Data.AccessToken == "" || res.Data.User.Email != email || res.cookie == nil {
		t.Fatalf("got %d %s", res.status, res.raw)
	}
	if res.cookie.Value == first || !res.cookie.HttpOnly || !res.cookie.Secure || res.cookie.Path != "/api/v1/auth" {
		t.Errorf("cookie = %+v", res.cookie)
	}
	if me := s.do(call{method: "GET", path: "/me", bearer: res.Data.AccessToken}); me.status != 200 {
		t.Errorf("me = %d %s", me.status, me.raw)
	}
	if again := s.refresh(res.cookie.Value); again.status != 200 {
		t.Errorf("the new token failed: %d %s", again.status, again.raw)
	}
}

func TestReusingARefreshTokenEndsThatLogin(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	stolen := s.login(email, password).cookie.Value
	otherDevice := s.login(email, password).cookie.Value
	current := s.refresh(stolen).cookie.Value

	if res := s.refresh(stolen); res.status != 401 || res.Code != "UNAUTHORIZED" {
		t.Errorf("reuse: got %d %s", res.status, res.raw)
	}
	if res := s.refresh(current); res.status != 401 {
		t.Errorf("the token of the same login survived: %d %s", res.status, res.raw)
	}
	if res := s.refresh(otherDevice); res.status != 200 {
		t.Errorf("another login was ended too: %d %s", res.status, res.raw)
	}
}

func TestRefreshRefusals(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	expiring := s.login(email, password).cookie.Value
	gone, gonePassword := s.seedAdmin()
	deactivated := s.login(gone, gonePassword).cookie.Value
	s.deactivate(gone)

	for name, token := range map[string]string{"no cookie": "", "unknown token": "nope", "deactivated User": deactivated} {
		if res := s.refresh(token); res.status != 401 {
			t.Errorf("%s: got %d %s", name, res.status, res.raw)
		}
	}
	s.now = s.now.Add(7 * 24 * time.Hour)
	if res := s.refresh(expiring); res.status != 401 {
		t.Errorf("after 7 days: got %d %s", res.status, res.raw)
	}
}

func TestLogoutRevokesTheRefreshToken(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	session := s.login(email, password)
	other, otherPassword := s.seedAdmin()
	victim := s.login(other, otherPassword).cookie.Value

	// Another User's cookie must not end that User's session.
	s.do(call{method: "POST", path: "/auth/logout", bearer: session.Data.AccessToken, refresh: victim})
	if res := s.refresh(victim); res.status != 200 {
		t.Errorf("another User was logged out: %d %s", res.status, res.raw)
	}

	res := s.do(call{method: "POST", path: "/auth/logout", bearer: session.Data.AccessToken, refresh: session.cookie.Value})
	if res.status != 200 || res.Code != "SUCCESS" {
		t.Fatalf("got %d %s", res.status, res.raw)
	}
	if res.cookie == nil || res.cookie.Value != "" || !res.cookie.Expires.Before(time.Now()) && res.cookie.MaxAge >= 0 {
		t.Errorf("the cookie is not cleared: %+v", res.cookie)
	}
	if after := s.refresh(session.cookie.Value); after.status != 401 {
		t.Errorf("refresh after logout: %d %s", after.status, after.raw)
	}
}

func TestPublicAuthEndpointsAreRateLimitedPerAddress(t *testing.T) {
	s := newServer(t)

	for i := range 30 {
		if res := s.refresh(""); res.status != 401 {
			t.Fatalf("request %d: got %d %s", i+1, res.status, res.raw)
		}
	}
	res := s.refresh("")
	if res.status != 429 || res.Code != "RATE_LIMITED" || res.retryAfter == "" {
		t.Errorf("got %d %s", res.status, res.raw)
	}
}

func TestAuthFailuresAreLoggedAsEvents(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	session := s.login(email, password)
	stolen := session.cookie.Value
	current := s.refresh(stolen).cookie.Value
	s.refresh(stolen)
	for range 6 {
		s.login(email, "wrong-password")
	}

	logs := s.logs.String()
	for _, want := range []string{
		`"event":"loginFailed"`,
		`"event":"loginLockedOut"`,
		`"event":"refreshTokenReused","userId":"` + session.Data.User.ID + `"`,
	} {
		if !strings.Contains(logs, want) {
			t.Errorf("no log with %s", want)
		}
	}
	for _, secret := range []string{password, "wrong-password", stolen, current, session.Data.AccessToken, email} {
		if strings.Contains(logs, secret) {
			t.Error("logs contain a secret or an email")
		}
	}
}

func TestSuccessfulRefreshesAreNotRateLimited(t *testing.T) {
	s := newServer(t)
	email, password := s.seedAdmin()
	token := s.login(email, password).cookie.Value

	for i := range 35 {
		res := s.refresh(token)
		if res.status != 200 {
			t.Fatalf("refresh %d: got %d %s", i+1, res.status, res.raw)
		}
		token = res.cookie.Value
	}
}
