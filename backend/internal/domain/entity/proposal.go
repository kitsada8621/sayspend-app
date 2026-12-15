package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// What a Proposal changes and how.
const (
	ProposalExpense = "expense"
	// ProposalOccurrence only creates: it records one Occurrence as an Expense.
	ProposalOccurrence    = "occurrence"
	ProposalFixedCost     = "fixedCost"
	ProposalIncome        = "income"
	ProposalCategory      = "category"
	ProposalPaymentMethod = "paymentMethod"

	ActionCreate = "create"
	ActionUpdate = "update"
	ActionDelete = "delete"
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
	// TargetID is the record an update changes, and Before what it said when proposed.
	TargetID string
	Before   *ProposedValues
	After    ProposedValues
	// Deletes are the records a delete removes, as they were when proposed. It has no TargetID,
	// Before or After.
	Deletes []DeleteTarget
	// NewCategory is the name of a Category that is created along with an Expense.
	NewCategory string
	CreatedAt   time.Time
	ResolvedAt  *time.Time
}

// RequiresSecondConfirmation is true for every delete.
func (p Proposal) RequiresSecondConfirmation() bool { return p.Action == ActionDelete }

// DeleteTarget is one record a delete lists.
type DeleteTarget struct {
	ID     string
	Values ProposedValues
}

// ProposedValues are the fields of one record. Each kind of record uses those it has: a
// Category or a Payment Method has a Name only.
type ProposedValues struct {
	Name   string
	Amount decimal.Decimal
	Date   time.Time
	// Category and PaymentMethod are nil for none.
	Category      *Label
	PaymentMethod *Label
	Paid          bool
	Note          string
	// FixedCostID and Month name the Occurrence an occurrence Proposal records (Month is YYYY-MM).
	FixedCostID string
	Month       string
	// InstallmentCount of a Fixed Cost is nil while it has no end.
	InstallmentCount *int
}
