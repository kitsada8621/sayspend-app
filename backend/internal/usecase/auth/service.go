// Package auth logs Users in and keeps their sessions.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/mail"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

const (
	// AccessTokenTTL is how long an access token is accepted.
	AccessTokenTTL = 15 * time.Minute
	// RefreshTokenTTL is how long a User stays logged in without using the app.
	RefreshTokenTTL = 7 * 24 * time.Hour

	// MaxEmailLength and the password lengths come from the API contract.
	MaxEmailLength    = 254
	MinPasswordLength = 8
	MaxPasswordLength = 128
)

// TokenReusedError reports a refresh token presented after it was revoked: it may be stolen.
type TokenReusedError struct {
	UserID string
}

func (e *TokenReusedError) Error() string { return "refresh token reused" }

// Identity is the authenticated User of a request.
type Identity struct {
	UserID string
	Role   entity.Role
}

// Session is what a successful login or refresh hands to the client.
type Session struct {
	AccessToken  string
	RefreshToken string
	User         entity.User
}

// Service is the authentication use case.
type Service struct {
	users  UserRepository
	tokens TokenRepository
	hasher PasswordHasher
	access AccessTokens
	now    func() time.Time
	// lockout counts logins per email, passwordLockout password changes per User id.
	lockout         lockout
	passwordLockout lockout
	decoy           string
}

// NewService wires the use case. now is the clock.
func NewService(users UserRepository, tokens TokenRepository, hasher PasswordHasher, access AccessTokens, now func() time.Time) (*Service, error) {
	// Unknown emails are checked against this hash, so they take as long as known ones.
	decoy, err := hasher.Hash(rand.Text())
	if err != nil {
		return nil, fmt.Errorf("prepare password check: %w", err)
	}
	return &Service{
		users:           users,
		tokens:          tokens,
		hasher:          hasher,
		access:          access,
		now:             now,
		lockout:         lockout{entries: map[string]attempts{}},
		passwordLockout: lockout{entries: map[string]attempts{}},
		decoy:           decoy,
	}, nil
}

// Login starts a session for an active User.
func (s *Service) Login(ctx context.Context, email, password string) (Session, error) {
	email = entity.NormalizeEmail(email)
	if wait, ok := s.lockout.attempt(email, s.now()); !ok {
		return Session{}, fmt.Errorf("login locked out: %w", &domain.Error{Code: domain.CodeRateLimited, RetryAfter: wait})
	}

	user, found, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		return Session{}, fmt.Errorf("find user: %w", err)
	}
	hash := s.decoy
	if found {
		hash = user.PasswordHash
	}
	matches, err := s.hasher.Verify(password, hash)
	if err != nil {
		return Session{}, fmt.Errorf("verify password: %w", err)
	}
	if !found || !matches || user.Status != entity.StatusActive {
		return Session{}, rejectedLogin()
	}
	s.lockout.reset(email)

	now := s.now()
	refresh, token := newLoginToken(user.ID, now)
	created, err := s.tokens.Create(ctx, token, user.PasswordHash, now)
	if err != nil {
		return Session{}, fmt.Errorf("store refresh token: %w", err)
	}
	if !created {
		return Session{}, rejectedLogin()
	}
	return s.session(user, refresh)
}

// Refresh trades a refresh token for a new session. Each token works once.
func (s *Service) Refresh(ctx context.Context, token string) (Session, error) {
	unauthorized := &domain.Error{Code: domain.CodeUnauthorized}
	if token == "" {
		return Session{}, unauthorized
	}
	refresh := newRefreshToken()
	now := s.now()
	next := entity.RefreshToken{Hash: hashToken(refresh), ExpiresAt: now.Add(RefreshTokenTTL)}
	user, ok, err := s.tokens.Rotate(ctx, hashToken(token), next, now)
	var reused *TokenReusedError
	if errors.As(err, &reused) {
		return Session{}, fmt.Errorf("%w: %w", err, unauthorized)
	}
	if err != nil {
		return Session{}, fmt.Errorf("rotate refresh token: %w", err)
	}
	if !ok {
		return Session{}, unauthorized
	}
	if user.Status != entity.StatusActive {
		// The User can no longer log in, so the session ends too.
		if err := s.tokens.Revoke(ctx, next.Hash, user.ID, now); err != nil {
			return Session{}, fmt.Errorf("revoke refresh token: %w", err)
		}
		return Session{}, unauthorized
	}
	return s.session(user, refresh)
}

// Logout ends the session of the refresh token. Without one there is nothing to end.
func (s *Service) Logout(ctx context.Context, identity Identity, token string) error {
	if token == "" {
		return nil
	}
	if err := s.tokens.Revoke(ctx, hashToken(token), identity.UserID, s.now()); err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}

// Authenticate checks an access token.
func (s *Service) Authenticate(token string) (Identity, error) {
	return s.access.Parse(token)
}

// Profile returns the User behind a request, while that User is still active.
func (s *Service) Profile(ctx context.Context, identity Identity) (entity.User, error) {
	user, found, err := s.users.FindByID(ctx, identity.UserID)
	if err != nil {
		return entity.User{}, fmt.Errorf("find user: %w", err)
	}
	if !found || user.Status != entity.StatusActive {
		return entity.User{}, &domain.Error{Code: domain.CodeUnauthorized}
	}
	return user, nil
}

// SetDisplayName sets the display name of the User behind a request, an empty one clearing it.
func (s *Service) SetDisplayName(ctx context.Context, identity Identity, displayName string) (entity.User, error) {
	user, found, err := s.users.SetDisplayName(ctx, identity.UserID, displayName)
	if err != nil {
		return entity.User{}, fmt.Errorf("set display name: %w", err)
	}
	if !found {
		return entity.User{}, &domain.Error{Code: domain.CodeUnauthorized}
	}
	return user, nil
}

// SeedAdmin creates an active Admin. It reports false, and changes nothing, when the email exists.
func (s *Service) SeedAdmin(ctx context.Context, email, password string) (bool, error) {
	email = entity.NormalizeEmail(email)
	if address, err := mail.ParseAddress(email); err != nil || address.Address != email || len(email) > MaxEmailLength {
		return false, errors.New("the seed admin email is not a valid email address")
	}
	if len(password) < MinPasswordLength || len(password) > MaxPasswordLength {
		return false, fmt.Errorf("the seed admin password must be %d to %d characters", MinPasswordLength, MaxPasswordLength)
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return false, fmt.Errorf("hash password: %w", err)
	}
	_, created, err := s.users.CreateIfAbsent(ctx, entity.User{
		Email:        email,
		PasswordHash: hash,
		Role:         entity.RoleAdmin,
		Status:       entity.StatusActive,
	})
	if err != nil {
		return false, fmt.Errorf("create admin: %w", err)
	}
	return created, nil
}

func (s *Service) session(user entity.User, refresh string) (Session, error) {
	access, err := s.access.Issue(Identity{UserID: user.ID, Role: user.Role}, AccessTokenTTL)
	if err != nil {
		return Session{}, fmt.Errorf("issue access token: %w", err)
	}
	return Session{AccessToken: access, RefreshToken: refresh, User: user}, nil
}

func rejectedLogin() error {
	return fmt.Errorf("login rejected: %w", &domain.Error{Code: domain.CodeUnauthorized, Reason: "invalid_credentials"})
}

// newLoginToken starts a new family. It returns the token for the client and its stored form.
func newLoginToken(userID string, now time.Time) (string, entity.RefreshToken) {
	refresh := newRefreshToken()
	return refresh, entity.RefreshToken{
		Hash:      hashToken(refresh),
		UserID:    userID,
		FamilyID:  rand.Text(),
		ExpiresAt: now.Add(RefreshTokenTTL),
	}
}

func newRefreshToken() string {
	return rand.Text() + rand.Text()
}

// hashToken needs no salt or stretching: the token is long and random.
func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
