package monthcalc

import (
	"math/big"
	"testing"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

func fixedCost(schedule *Recurring) FixedCost { return FixedCost{Schedule: *schedule} }

func fixedCostTotal(m valueobject.Month, fixedCosts ...FixedCost) *big.Int {
	return Calculate(m, nil, Occurrences(m, fixedCosts), new(big.Int)).FixedCostUnrecorded
}

// Scenarios 6 and 10 of the domain model: a Fixed Cost turned off still has its Occurrence
// that Month, and none before its creation Month.
func TestOccurrences(t *testing.T) {
	netflix := created(time.March, 400)
	netflix.TurnOffAfter(month(time.March))
	again := created(time.January, 10)
	again.TurnOffAfter(month(time.January))
	again.SetAmount(month(time.April), baht(12))
	again.TurnOn(month(time.April))

	for i, want := range [5]int64{10, 0, 400, 12, 12} {
		m := month(time.Month(i + 1))
		if got := fixedCostTotal(m, fixedCost(netflix), fixedCost(again)); got.Cmp(baht(want)) != 0 {
			t.Errorf("%s: %s satang, want %d baht", m, got, want)
		}
	}
}

func TestAnOccurrenceIsRecordedByItsExpense(t *testing.T) {
	electricity := fixedCost(created(time.January, 1000))
	if got := Occurrences(month(time.January), []FixedCost{electricity})[0]; got.Recorded || got.Paid || got.ExpenseID != "" {
		t.Errorf("unrecorded: %+v", got)
	}

	electricity.ExpenseID, electricity.Paid = "e1", false
	got := Occurrences(month(time.January), []FixedCost{electricity})[0]
	if !got.Recorded || got.Paid || got.ExpenseID != "e1" || got.Amount.Cmp(baht(1000)) != 0 {
		t.Errorf("recorded, unpaid: %+v", got)
	}

	electricity.Paid = true
	if got := Occurrences(month(time.January), []FixedCost{electricity})[0]; !got.Paid {
		t.Errorf("recorded, paid: %+v", got)
	}
}

// Scenarios 1, 2 and 3: a loan of 10 installments ends by what was paid, not by the Months gone by.
func TestInstallmentRule(t *testing.T) {
	ten := 10
	for name, c := range map[string]struct {
		count             *int
		paidBefore        int
		exists            bool
		installmentNumber int
	}{
		"no end":                                 {nil, 50, true, 0},
		"the Month after an unpaid one":          {&ten, 1, true, 2},
		"the last installment":                   {&ten, 9, true, 10},
		"every installment was paid before":      {&ten, 10, false, 0},
		"more were paid than the count now asks": {&ten, 12, false, 0},
	} {
		loan := fixedCost(created(time.January, 400))
		loan.InstallmentCount, loan.PaidBefore = c.count, c.paidBefore
		got := Occurrences(month(time.March), []FixedCost{loan})
		if (len(got) == 1) != c.exists {
			t.Errorf("%s: %d Occurrences", name, len(got))
			continue
		}
		if !c.exists {
			continue
		}
		number := 0
		if got[0].InstallmentNumber != nil {
			number = *got[0].InstallmentNumber
		}
		if number != c.installmentNumber {
			t.Errorf("%s: installment %d, want %d", name, number, c.installmentNumber)
		}
	}
}

func TestInstallments(t *testing.T) {
	ten := 10
	for name, c := range map[string]struct {
		count     *int
		marked    int
		paid      int
		remaining int // -1 is none
	}{
		"no end":                  {nil, 3, 3, -1},
		"some left":               {&ten, 3, 3, 7},
		"no more than it can ask": {&ten, 12, 10, 0},
	} {
		paid, left := Installments(c.count, c.marked)
		remaining := -1
		if left != nil {
			remaining = *left
		}
		if paid != c.paid || remaining != c.remaining {
			t.Errorf("%s: paid %d remaining %d", name, paid, remaining)
		}
	}
}
