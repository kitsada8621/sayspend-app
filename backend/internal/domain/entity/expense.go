package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// Limits of an Expense, from the API contract.
const (
	MaxExpenseNameLength = 100
	MaxExpenseNoteLength = 500
)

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
	// Note is empty when there is none.
	Note      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
