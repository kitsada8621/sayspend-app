package user

import (
	"context"
	"errors"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// ErrActorNotAdmin reports that the Admin making a change stopped being an active Admin.
var ErrActorNotAdmin = errors.New("the actor is not an active admin")

// Repository stores the accounts an Admin manages.
type Repository interface {
	// List returns Users from the oldest, and how many there are in all. An empty status means any.
	List(ctx context.Context, status entity.Status, offset, limit int) ([]entity.User, int, error)
	// FindByID reports false when there is no such User.
	FindByID(ctx context.Context, id string) (entity.User, bool, error)
	// CreateIfAbsent returns the stored User, and reports false when the email is already taken.
	CreateIfAbsent(ctx context.Context, user entity.User) (entity.User, bool, error)
	// SetStatus changes a User and, on deactivation, revokes their refresh tokens. It is all or
	// nothing, reports false when there is no such User and returns ErrActorNotAdmin when
	// actorID is not an active Admin.
	SetStatus(ctx context.Context, actorID, targetID string, status entity.Status) (entity.User, bool, error)
	// Delete removes a User with all their data, under the same conditions as SetStatus.
	Delete(ctx context.Context, actorID, targetID string) (bool, error)
}

// PasswordHasher hashes passwords.
type PasswordHasher interface {
	Hash(password string) (string, error)
}
