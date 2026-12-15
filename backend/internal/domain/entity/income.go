package entity

import "github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"

// MaxIncomeNameLength comes from the API contract.
const MaxIncomeNameLength = 100

// Income is money that comes in every Month in which it is Active.
type Income struct {
	ID       string
	Name     string
	Schedule monthcalc.Recurring
	// Deleted hides it. Its past Months still count.
	Deleted bool
}
