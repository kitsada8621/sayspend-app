package income

import (
	"context"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// Repository stores Incomes. Every method sees only the Incomes of userID that are not deleted.
type Repository interface {
	// List returns a page of Incomes, oldest first, and how many there are in all. A non-nil
	// active keeps those that are, or are not, Active in current.
	List(ctx context.Context, userID string, current valueobject.Month, active *bool, offset, limit int) ([]entity.Income, int, error)
	// Find reports false when the User has no such Income.
	Find(ctx context.Context, userID, id string) (entity.Income, bool, error)
	Create(ctx context.Context, userID string, income entity.Income) (id string, err error)
	// Change stores what change makes of the Income, with no other change in between. It
	// reports false when the User has no such Income.
	Change(ctx context.Context, userID, id string, change func(*entity.Income)) (entity.Income, bool, error)
}
