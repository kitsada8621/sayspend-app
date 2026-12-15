package entity

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// Limits of an Expense, from the API contract.
const (
	MaxExpenseNameLength = 100
	MaxExpenseNoteLength = 500
)

// OccurrenceRef names the Occurrence an Expense records: a Fixed Cost in a Month.
type OccurrenceRef struct {
	FixedCostID string
	Month       valueobject.Month
}

// Expense is money paid once.
type Expense struct {
	ID     string
	Name   string
	Amount decimal.Decimal
	// Date is a calendar day, held as midnight UTC.
	Date time.Time
	// Category and PaymentMethod are nil when the Expense has none.
	Category      *Label
	PaymentMethod *Label
	Paid          bool
	// Occurrence is the Occurrence it records, or nil when it records none.
	Occurrence *OccurrenceRef
	// Note is empty when there is none.
	Note      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
