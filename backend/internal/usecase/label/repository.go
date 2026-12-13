package label

import (
	"context"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// Repository stores one kind of Label. Every method sees only the items of userID.
type Repository interface {
	// List returns Labels ordered by name, and how many there are in all.
	List(ctx context.Context, userID string, offset, limit int) ([]entity.Label, int, error)
	// FindByName ignores case, and reports false when the User has no Label of that name.
	FindByName(ctx context.Context, userID, name string) (entity.Label, bool, error)
	// Create returns domain.ErrNameTaken when the User has a Label of that name.
	Create(ctx context.Context, userID, name string) (entity.Label, error)
	// Rename reports false when the User has no such Label, and returns domain.ErrNameTaken
	// like Create.
	Rename(ctx context.Context, userID, id, name string) (bool, error)
	// Delete reports false when the User has no such Label.
	Delete(ctx context.Context, userID, id string) (bool, error)
}
