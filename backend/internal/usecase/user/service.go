// Package user lets an Admin manage accounts. It never touches financial data.
package user

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// 16 characters of rand.Text carry 80 bits.
const temporaryPasswordLength = 16

// Service is the account management use case. Its callers must have checked the Admin role.
type Service struct {
	users  Repository
	hasher PasswordHasher
}

// NewService wires the use case.
func NewService(users Repository, hasher PasswordHasher) *Service {
	return &Service{users: users, hasher: hasher}
}

// List returns one page of Users and how many match. An empty status means any.
func (s *Service) List(ctx context.Context, status entity.Status, page, pageSize int) ([]entity.User, int, error) {
	users, total, err := s.users.List(ctx, status, (page-1)*pageSize, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	return users, total, nil
}

// Create adds an active User and returns their Temporary Password, which is not stored.
func (s *Service) Create(ctx context.Context, email string) (entity.User, string, error) {
	password, hash, err := s.temporaryPassword()
	if err != nil {
		return entity.User{}, "", err
	}
	created, ok, err := s.users.CreateIfAbsent(ctx, entity.User{
		Email:        entity.NormalizeEmail(email),
		PasswordHash: hash,
		Role:         entity.RoleUser,
		Status:       entity.StatusActive,
	})
	if err != nil {
		return entity.User{}, "", fmt.Errorf("create user: %w", err)
	}
	if !ok {
		return entity.User{}, "", &domain.Error{Code: domain.CodeConflict, Reason: "email_taken"}
	}
	return created, password, nil
}

// ResetPassword gives another active User a new Temporary Password, which is not stored.
func (s *Service) ResetPassword(ctx context.Context, actorID, targetID string) (string, error) {
	// Their own password needs the current one, which this route does not ask for.
	if actorID == targetID {
		return "", &domain.Error{Code: domain.CodeBusinessRule, Reason: "own_password"}
	}
	password, hash, err := s.temporaryPassword()
	if err != nil {
		return "", err
	}
	target, found, err := s.users.SetPassword(ctx, actorID, targetID, hash)
	if err != nil {
		return "", changeError("reset password", err)
	}
	if !found {
		return "", &domain.Error{Code: domain.CodeNotFound}
	}
	if target.Status != entity.StatusActive {
		return "", &domain.Error{Code: domain.CodeBusinessRule}
	}
	return password, nil
}

func (s *Service) temporaryPassword() (password, hash string, err error) {
	password = rand.Text()[:temporaryPasswordLength]
	hash, err = s.hasher.Hash(password)
	if err != nil {
		return "", "", fmt.Errorf("hash password: %w", err)
	}
	return password, hash, nil
}

// SetStatus deactivates or reactivates another User.
func (s *Service) SetStatus(ctx context.Context, actorID, targetID string, status entity.Status) (entity.User, error) {
	if status == entity.StatusDeactivated {
		if err := refuseSelf(actorID, targetID); err != nil {
			return entity.User{}, err
		}
	}
	target, found, err := s.users.FindByID(ctx, targetID)
	if err != nil {
		return entity.User{}, fmt.Errorf("find user: %w", err)
	}
	if !found {
		return entity.User{}, &domain.Error{Code: domain.CodeNotFound}
	}
	// Only accepting the Invitation moves a User on from invited.
	if target.Status == entity.StatusInvited {
		return entity.User{}, &domain.Error{Code: domain.CodeBusinessRule}
	}
	changed, found, err := s.users.SetStatus(ctx, actorID, targetID, status)
	if err != nil {
		return entity.User{}, changeError("set user status", err)
	}
	if !found {
		return entity.User{}, &domain.Error{Code: domain.CodeNotFound}
	}
	return changed, nil
}

// Delete permanently removes another User with all their data.
func (s *Service) Delete(ctx context.Context, actorID, targetID string) error {
	if err := refuseSelf(actorID, targetID); err != nil {
		return err
	}
	found, err := s.users.Delete(ctx, actorID, targetID)
	if err != nil {
		return changeError("delete user", err)
	}
	if !found {
		return &domain.Error{Code: domain.CodeNotFound}
	}
	return nil
}

// refuseSelf also keeps the last Admin: the actor is an active Admin, so removing anyone
// else leaves at least one.
func refuseSelf(actorID, targetID string) error {
	if actorID == targetID {
		return &domain.Error{Code: domain.CodeBusinessRule, Reason: "own_account"}
	}
	return nil
}

func changeError(action string, err error) error {
	// The Admin lost the role after the request was let in.
	if errors.Is(err, domain.ErrActorNotAdmin) {
		return &domain.Error{Code: domain.CodeUnauthorized}
	}
	return fmt.Errorf("%s: %w", action, err)
}
