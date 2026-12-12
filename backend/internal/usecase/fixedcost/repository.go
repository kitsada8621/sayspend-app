package fixedcost

import (
	"context"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// Repository stores Fixed Costs. Every method sees only the Fixed Costs of userID that are not deleted.
type Repository interface {
	// List returns a page of Fixed Costs, oldest first, and how many there are in all. A non-nil
	// active keeps those that are, or are not, switched on.
	List(ctx context.Context, userID string, active *bool, offset, limit int) ([]entity.FixedCost, int, error)
	// Find reports false when the User has no such Fixed Cost.
	Find(ctx context.Context, userID, id string) (entity.FixedCost, bool, error)
	Create(ctx context.Context, userID string, fixedCost entity.FixedCost) (id string, err error)
	// Change stores what change makes of the Fixed Cost, with no other change in between. It
	// reports false when the User has no such Fixed Cost.
	Change(ctx context.Context, userID, id string, change func(*entity.FixedCost)) (entity.FixedCost, bool, error)
	// InMonth returns what tells the Occurrence of each Fixed Cost Active in m, deleted ones
	// included, oldest Fixed Cost first.
	InMonth(ctx context.Context, userID string, m valueobject.Month) ([]monthcalc.FixedCost, error)
	// ChangeOccurrence stores the Actual and Paid that change leaves for the Month m, with no
	// other change in between, and returns how the Fixed Cost then stands. A deleted Fixed
	// Cost is found too, as its past Occurrences remain. Nothing is stored when change fails.
	ChangeOccurrence(ctx context.Context, userID, id string, m valueobject.Month,
		change func(*monthcalc.FixedCost) error) (monthcalc.FixedCost, bool, error)
}
