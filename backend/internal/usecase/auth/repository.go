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
	// CreateIfAbsent reports false when the email is already taken.
	CreateIfAbsent(ctx context.Context, user entity.User) (bool, error)
}

// TokenRepository stores refresh tokens.
type TokenRepository interface {
	// Create also drops the User's expired tokens.
	Create(ctx context.Context, token entity.RefreshToken, now time.Time) error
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
