package auth

import (
	"context"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// UserRepository stores Users. The finders report false when there is no such User.
type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (entity.User, bool, error)
	FindByID(ctx context.Context, id string) (entity.User, bool, error)
	// CreateIfAbsent returns the stored User, and reports false when the email is already taken.
	CreateIfAbsent(ctx context.Context, user entity.User) (entity.User, bool, error)
	// SetDisplayName stores the display name of an active User, an empty one clearing it, and
	// returns the User. It reports false when there is no such active User.
	SetDisplayName(ctx context.Context, userID, displayName string) (entity.User, bool, error)
	// ChangePassword replaces oldHash with newHash and every refresh token of the User with
	// session. It is all or nothing, and reports false when oldHash is no longer current
	// or the User is no longer active.
	ChangePassword(ctx context.Context, userID, oldHash, newHash string, session entity.RefreshToken) (bool, error)
}

// TokenRepository stores refresh tokens.
type TokenRepository interface {
	// Create also drops the User's expired tokens. It stores nothing and reports false when
	// passwordHash, which the login was checked against, is no longer current or the User is
	// no longer active.
	Create(ctx context.Context, token entity.RefreshToken, passwordHash string, now time.Time) (bool, error)
	// Rotate revokes the usable token with oldHash and stores next in its family, returning
	// its User. It is all or nothing: a failure leaves the old token usable. It reports false when oldHash is not usable, and a *TokenReusedError when
	// oldHash was already revoked, after revoking the whole family.
	Rotate(ctx context.Context, oldHash []byte, next entity.RefreshToken, now time.Time) (entity.User, bool, error)
	// Revoke ends the family of the token, if the token belongs to userID.
	Revoke(ctx context.Context, hash []byte, userID string, now time.Time) error
}

// PasswordHasher hashes and verifies passwords.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, hash string) (bool, error)
}

// AccessTokens issues and checks access tokens.
type AccessTokens interface {
	Issue(identity Identity, ttl time.Duration) (string, error)
	// Parse returns a *domain.Error for a token that is invalid or expired.
	Parse(token string) (Identity, error)
}
