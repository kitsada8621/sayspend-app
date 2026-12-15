package monthcalc

import (
	"math/big"

	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// FixedCost is what it takes to tell the Occurrence of a Fixed Cost in one Month.
type FixedCost struct {
	ID       string
	Name     string
	Schedule Recurring
	// InstallmentCount is how many paid Occurrences end it, or nil while it has no end.
	InstallmentCount *int
	// PaidBefore counts the Months before the one asked about whose Expense is paid and in
	// which it was Active. PaidInAll counts such Months whenever they are.
	PaidBefore int
	PaidInAll  int
	// ExpenseID is the Expense that records the Occurrence of the Month asked about, empty
	// while none does. Paid is that Expense's Paid Status.
	ExpenseID string
	Paid      bool
}

// Occurrence is a Fixed Cost appearing in a Month. Amounts are in satang.
type Occurrence struct {
	FixedCostID string
	Name        string
	Month       valueobject.Month
	Amount      *big.Int
	// Recorded says an Expense records it, which is ExpenseID. Paid is that Expense's Paid
	// Status, and false while it is unrecorded.
	Recorded  bool
	ExpenseID string
	Paid      bool
	// InstallmentNumber is which installment this would be. It and InstallmentCount are nil
	// while there is no end.
	InstallmentNumber *int
	InstallmentCount  *int
	InstallmentsPaid  int
	// InstallmentsRemaining is nil while there is no end.
	InstallmentsRemaining *int
}

// Occurrences returns the Occurrence of each of fixedCosts that appears in m, in their order.
func Occurrences(m valueobject.Month, fixedCosts []FixedCost) []Occurrence {
	var occurrences []Occurrence
	for _, f := range fixedCosts {
		// Paid Occurrences use up installments, Months alone do not.
		if !f.Schedule.ActiveIn(m) || f.InstallmentCount != nil && f.PaidBefore >= *f.InstallmentCount {
			continue
		}
		o := Occurrence{
			FixedCostID:      f.ID,
			Name:             f.Name,
			Month:            m,
			Amount:           f.Schedule.AmountAt(m),
			Recorded:         f.ExpenseID != "",
			ExpenseID:        f.ExpenseID,
			Paid:             f.Paid,
			InstallmentCount: f.InstallmentCount,
		}
		if f.InstallmentCount != nil {
			number := f.PaidBefore + 1
			o.InstallmentNumber = &number
		}
		o.InstallmentsPaid, o.InstallmentsRemaining = Installments(f.InstallmentCount, f.PaidInAll)
		occurrences = append(occurrences, o)
	}
	return occurrences
}

// Installments turns how many Months have a paid Expense into the installments paid and, when
// there is an end, the installments remaining. A tick past the end is no installment.
func Installments(count *int, ticked int) (paid int, remaining *int) {
	if count == nil {
		return ticked, nil
	}
	paid = min(ticked, *count)
	left := *count - paid
	return paid, &left
}
