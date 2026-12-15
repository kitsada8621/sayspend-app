package proposal

import (
	"context"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/usecase/expense"
	"github.com/kitsada8621/sayspend-app/internal/usecase/fixedcost"
	"github.com/kitsada8621/sayspend-app/internal/usecase/income"
	"github.com/kitsada8621/sayspend-app/internal/usecase/label"
)

// Records are the repositories a confirmation writes to, all within its transaction.
type Records struct {
	Expenses       expense.Repository
	Categories     label.Repository
	PaymentMethods label.Repository
	FixedCosts     fixedcost.Repository
	Incomes        income.Repository
}

// Repository stores Proposals. Every method sees only the Proposals of userID, and reports
// false when the User has no such Proposal.
type Repository interface {
	Create(ctx context.Context, userID string, proposal entity.Proposal) (entity.Proposal, error)
	Find(ctx context.Context, userID, id string) (entity.Proposal, bool, error)
	// Resolve locks a Proposal and stores what change returns, together with what change
	// wrote to records. When change fails, nothing is stored.
	Resolve(ctx context.Context, userID, id string,
		change func(entity.Proposal, Records) (entity.Proposal, error)) (entity.Proposal, bool, error)
}
