package auth

import (
	"context"
	"fmt"

	"github.com/kitsada8621/sayspend-app/internal/domain"
)

// ChangePassword replaces the password of the User and ends every session. It returns the
// refresh token of a new one, so that the browser asking for the change stays logged in.
func (s *Service) ChangePassword(ctx context.Context, identity Identity, current, next string) (string, error) {
	if wait, ok := s.passwordLockout.attempt(identity.UserID, s.now()); !ok {
		return "", fmt.Errorf("password change locked out: %w", &domain.Error{Code: domain.CodeRateLimited, RetryAfter: wait})
	}

	user, err := s.Profile(ctx, identity)
	if err != nil {
		return "", err
	}
	matches, err := s.hasher.Verify(current, user.PasswordHash)
	if err != nil {
		return "", fmt.Errorf("verify password: %w", err)
	}
	wrongPassword := &domain.Error{
		Code:   domain.CodeValidation,
		Fields: []domain.FieldError{{Field: "currentPassword", Rule: "incorrectPassword"}},
	}
	if !matches {
		return "", fmt.Errorf("password change rejected: %w", wrongPassword)
	}
	s.passwordLockout.reset(identity.UserID)

	hash, err := s.hasher.Hash(next)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	refresh, token := newLoginToken(user.ID, s.now())
	changed, err := s.users.ChangePassword(ctx, user.ID, user.PasswordHash, hash, token)
	if err != nil {
		return "", fmt.Errorf("change password: %w", err)
	}
	if !changed {
		// Another change got there first.
		return "", fmt.Errorf("password change rejected: %w", wrongPassword)
	}
	return refresh, nil
}
