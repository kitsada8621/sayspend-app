package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// What a Proposal changes and how.
const (
	ProposalExpense  = "expense"
	ProposalCategory = "category"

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
	// TargetID is the record an update changes, and Before what it said when proposed.
	TargetID string
	Before   *ProposedValues
	After    ProposedValues
	// NewCategory is the name of a Category that is created along with an Expense.
	NewCategory string
	CreatedAt   time.Time
	ResolvedAt  *time.Time
}

// ProposedValues are the fields of an Expense. A Category has a Name only.
type ProposedValues struct {
	Name   string
	Amount decimal.Decimal
	Date   time.Time
	// Category and PaymentMethod are nil for none.
	Category      *Label
	PaymentMethod *Label
	Paid          bool
	Note          string
}
