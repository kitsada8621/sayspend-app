package entity

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// What a Proposal changes and how.
const (
	ProposalExpense       = "expense"
	ProposalOccurrence    = "occurrence"
	ProposalFixedCost     = "fixedCost"
	ProposalIncome        = "income"
	ProposalCategory      = "category"
	ProposalPaymentMethod = "paymentMethod"

	ActionCreate = "create"
	ActionUpdate = "update"
)

// The states of a Proposal. It leaves pending once.
const (
	ProposalPending   = "pending"
	ProposalConfirmed = "confirmed"
	ProposalCancelled = "cancelled"
)

// Proposal is a change the agent suggests. Nothing changes until the User confirms it.
type Proposal struct {
	ID             string
	ConversationID string
	Entity         string
	Action         string
	Status         string
	// TargetID is the record an update changes, and Before what it said when proposed. For an
	// Occurrence it is its Fixed Cost.
	TargetID string
	Before   *ProposedValues
	After    ProposedValues
	// NewCategory is the name of a Category that is created along with an Expense.
	NewCategory string
	CreatedAt   time.Time
	ResolvedAt  *time.Time
}

// ProposedValues are the fields of one record. Each kind of record uses those it has: a
// Category or a Payment Method has a Name only.
type ProposedValues struct {
	Name string
	// Amount of an Occurrence is its estimate.
	Amount decimal.Decimal
	Date   time.Time
	// Category and PaymentMethod are nil for none.
	Category      *Label
	PaymentMethod *Label
	Paid          bool
	Note          string
	// InstallmentCount of a Fixed Cost is nil while it has no end.
	InstallmentCount *int
	// Month and ActualAmount are of an Occurrence. ActualAmount is nil for the estimate.
	Month        valueobject.Month
	ActualAmount *decimal.Decimal
}
