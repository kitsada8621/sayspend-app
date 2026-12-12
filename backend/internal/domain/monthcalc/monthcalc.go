// Package monthcalc computes the totals of a Month. It depends on the standard library only,
// and everything that shows a total calls it. Amounts are whole satang in big.Int, which is
// exact and cannot overflow.
package monthcalc

import (
	"math/big"

	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// Summary is the totals of a Month, in satang.
type Summary struct {
	Income    *big.Int
	FixedCost *big.Int
	Expense   *big.Int
	// Spending is FixedCost and Expense together.
	Spending *big.Int
	// Leftover is Income less Spending. It can be negative.
	Leftover *big.Int
}

// Calculate totals m. occurrences are those of m, whose Paid Status never matters here, and
// expense is what the Expenses dated in m add up to.
func Calculate(m valueobject.Month, incomes []*Recurring, occurrences []Occurrence, expense *big.Int) Summary {
	s := Summary{Income: new(big.Int), FixedCost: new(big.Int), Expense: new(big.Int).Set(expense)}
	for _, income := range incomes {
		if income.ActiveIn(m) {
			s.Income.Add(s.Income, income.AmountAt(m))
		}
	}
	for _, occurrence := range occurrences {
		s.FixedCost.Add(s.FixedCost, occurrence.Effective())
	}
	s.Spending = new(big.Int).Add(s.FixedCost, s.Expense)
	s.Leftover = new(big.Int).Sub(s.Income, s.Spending)
	return s
}
