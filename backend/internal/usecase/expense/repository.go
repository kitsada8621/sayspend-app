package expense

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// Input is what a User writes into an Expense.
type Input struct {
	Name   string
	Amount decimal.Decimal
	Date   time.Time
	// CategoryID and PaymentMethodID are empty for none.
	CategoryID      string
	PaymentMethodID string
	Paid            bool
	Note            string
}

// OccurrenceExpense is an Expense to create that records the Occurrence of a Fixed Cost. The
// store gives it the name, Category and Payment Method of the Fixed Cost.
type OccurrenceExpense struct {
	FixedCostID string
	Amount      decimal.Decimal
	Paid        bool
	Note        string
}

// LabelFilter narrows a list to the Expenses with any of the labels in IDs, and to those
// without one when None is set. Zero keeps all.
type LabelFilter struct {
	IDs  []string
	None bool
}

// Filter narrows the list. A zero From or To leaves that end open.
type Filter struct {
	From, To      time.Time
	Category      LabelFilter
	PaymentMethod LabelFilter
	// Paid is nil to keep both.
	Paid *bool
}

// Repository stores Expenses. Every method sees only the Expenses of userID.
type Repository interface {
	// List returns a page of the filtered Expenses, newest first, with how many there are
	// and what they add up to in all.
	List(ctx context.Context, userID string, filter Filter, offset, limit int) ([]entity.Expense, int, decimal.Decimal, error)
	// Find reports false when the User has no such Expense.
	Find(ctx context.Context, userID, id string) (entity.Expense, bool, error)
	// Create returns domain.ErrUnknownCategory or domain.ErrUnknownPaymentMethod when the
	// input names a label the User does not have.
	Create(ctx context.Context, userID string, input Input) (id string, err error)
	// Update reports false when the User has no such Expense, and fails on labels like Create.
	Update(ctx context.Context, userID, id string, input Input) (bool, error)
	// Delete reports false when the User has no such Expense.
	Delete(ctx context.Context, userID, id string) (bool, error)
	// RecordOccurrences creates, in one transaction, the Expenses that plan asks for, each
	// dated date and linked to the Occurrence of m of its Fixed Cost, and returns them in that
	// order. The Fixed Costs ids name are locked first so that recordings take turns, and plan
	// sees those of them Active in m, deleted ones included, as they then stand. It reports
	// false when one of ids is not a Fixed Cost of the User. Nothing is stored when plan fails.
	RecordOccurrences(ctx context.Context, userID string, m valueobject.Month, date time.Time, ids []string,
		plan func(active []monthcalc.FixedCost) ([]OccurrenceExpense, error)) ([]entity.Expense, bool, error)
}
