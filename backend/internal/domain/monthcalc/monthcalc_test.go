package monthcalc

import (
	"math/big"
	"testing"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

func month(m time.Month) valueobject.Month { return valueobject.Month{Year: 2026, Month: m} }

// baht is an amount of whole baht, as satang.
func baht(n int64) *big.Int { return big.NewInt(n * 100) }

func created(m time.Month, amount int64) *Recurring {
	r := &Recurring{}
	r.SetAmount(month(m), baht(amount))
	r.TurnOn(month(m))
	return r
}

// The expected incomes of January to April.
func TestEffectiveMonthRules(t *testing.T) {
	for name, c := range map[string]struct {
		build func() []*Recurring
		want  [4]int64
	}{
		"a new Income counts from its Month": {
			func() []*Recurring { return []*Recurring{created(time.February, 100)} },
			[4]int64{0, 100, 100, 100},
		},
		"scenario 4: an edited salary changes from March": {
			func() []*Recurring {
				salary := created(time.January, 30000)
				salary.SetAmount(month(time.March), baht(32000))
				return []*Recurring{salary}
			},
			[4]int64{30000, 30000, 32000, 32000},
		},
		"scenario 5: a new salary replaces the old one in March": {
			func() []*Recurring {
				old := created(time.January, 30000)
				old.TurnOff(month(time.March))
				return []*Recurring{old, created(time.March, 40000)}
			},
			[4]int64{30000, 30000, 40000, 40000},
		},
		"the last edit of a Month wins": {
			func() []*Recurring {
				r := created(time.January, 1)
				r.SetAmount(month(time.March), baht(2))
				r.SetAmount(month(time.March), baht(3))
				return []*Recurring{r}
			},
			[4]int64{1, 1, 3, 3},
		},
		"off then on in one Month keeps it counted": {
			func() []*Recurring {
				r := created(time.January, 5)
				r.TurnOff(month(time.March))
				r.TurnOn(month(time.March))
				r.TurnOn(month(time.March))
				return []*Recurring{r}
			},
			[4]int64{5, 5, 5, 5},
		},
		"back on later leaves a gap": {
			func() []*Recurring {
				r := created(time.January, 5)
				r.TurnOff(month(time.February))
				r.TurnOff(month(time.March))
				r.TurnOn(month(time.April))
				return []*Recurring{r}
			},
			[4]int64{5, 0, 0, 5},
		},
		"off in the Month it was created never counts": {
			func() []*Recurring {
				r := created(time.February, 5)
				r.TurnOff(month(time.February))
				return []*Recurring{r}
			},
			[4]int64{0, 0, 0, 0},
		},
	} {
		incomes := c.build()
		for i, want := range c.want {
			m := month(time.Month(i + 1))
			if got := Calculate(m, incomes, nil, new(big.Int)).Income; got.Cmp(baht(want)) != 0 {
				t.Errorf("%s: %s = %s satang, want %d baht", name, m, got, want)
			}
		}
	}
}

func TestCalculate(t *testing.T) {
	huge, _ := new(big.Int).SetString("999999999999999999", 10)
	for name, c := range map[string]struct {
		incomes     []*Recurring
		occurrences []*big.Int
		expense     *big.Int
		want        [5]string // income, fixedCost, expense, spending, leftover
	}{
		"no data": {nil, nil, new(big.Int), [5]string{"0", "0", "0", "0", "0"}},
		"Leftover takes off both kinds of spending": {
			[]*Recurring{created(time.January, 100)}, []*big.Int{baht(30), baht(1)}, baht(9),
			[5]string{"10000", "3100", "900", "4000", "6000"},
		},
		"Leftover can be negative": {nil, nil, baht(1), [5]string{"0", "0", "100", "100", "-100"}},
		"sums past 64 bits stay exact": {
			nil, repeated(huge, 10), huge,
			[5]string{"0", "9999999999999999990", "999999999999999999", "10999999999999999989", "-10999999999999999989"},
		},
	} {
		s := Calculate(month(time.January), c.incomes, c.occurrences, c.expense)
		got := [5]string{s.Income.String(), s.FixedCost.String(), s.Expense.String(), s.Spending.String(), s.Leftover.String()}
		if got != c.want {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}

func repeated(amount *big.Int, n int) []*big.Int {
	amounts := make([]*big.Int, n)
	for i := range amounts {
		amounts[i] = amount
	}
	return amounts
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
		got := Calculate(m, nil, Occurrences(m, []*Recurring{netflix, again}), new(big.Int)).FixedCost
		if got.Cmp(baht(want)) != 0 {
			t.Errorf("%s: %s satang, want %d baht", m, got, want)
		}
	}
}
