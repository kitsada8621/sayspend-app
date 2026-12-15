package entity

import "github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"

// The limits of a Fixed Cost come from the API contract.
const (
	MaxFixedCostNameLength = 100
	MaxInstallmentCount    = 600
)

// FixedCost is money that goes out every Month in which it is Active.
type FixedCost struct {
	ID   string
	Name string
	// InstallmentCount is how many paid Occurrences end it, or nil while it has no end.
	InstallmentCount *int
	Schedule         monthcalc.Recurring
	// Category and PaymentMethod are nil for none.
	Category      *Label
	PaymentMethod *Label
	// PaidMonths counts the Months whose Expense is paid and in which it was Active.
	PaidMonths int
	// Deleted hides it. Its past Months still count.
	Deleted bool
}
