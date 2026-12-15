package security

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/usecase/auth"
)

const (
	issuer    = "sayspend-api"
	audience  = "sayspend-web"
	clockSkew = 30 * time.Second
)

// JWT issues and checks HS256 access tokens.
type JWT struct {
	signingKey []byte
	now        func() time.Time
}

// NewJWT signs with signingKey and reads the time from now.
func NewJWT(signingKey []byte, now func() time.Time) *JWT {
	return &JWT{signingKey: signingKey, now: now}
}

type claims struct {
	jwt.RegisteredClaims
	Role entity.Role `json:"role"`
}

// Issue signs an access token that lasts ttl.
func (j *JWT) Issue(identity auth.Identity, ttl time.Duration) (string, error) {
	now := j.now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Audience:  jwt.ClaimStrings{audience},
			Subject:   identity.UserID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
		Role: identity.Role,
	})
	return token.SignedString(j.signingKey)
}

// Parse checks signature, method, issuer, audience and expiry.
func (j *JWT) Parse(token string) (auth.Identity, error) {
	var parsed claims
	_, err := jwt.ParseWithClaims(token, &parsed,
		func(*jwt.Token) (any, error) { return j.signingKey, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithAudience(audience),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(clockSkew),
		jwt.WithTimeFunc(j.now),
	)
	if err != nil {
		code := domain.CodeUnauthorized
		if errors.Is(err, jwt.ErrTokenExpired) {
			code = domain.CodeTokenExpired
		}
		return auth.Identity{}, fmt.Errorf("access token rejected (%v): %w", err, &domain.Error{Code: code})
	}
	return auth.Identity{UserID: parsed.Subject, Role: parsed.Role}, nil
}
