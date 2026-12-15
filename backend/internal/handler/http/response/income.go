package response

import (
	"math/big"

	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
	"github.com/kitsada8621/sayspend-app/internal/usecase/income"
)

// Income is an Income as the API shows it.
type Income struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Amount string `json:"amount"`
	Active bool   `json:"active"`
}

// NewIncome maps an Income to its DTO.
func NewIncome(i income.Income) Income {
	return Income{ID: i.ID, Name: i.Name, Amount: i.Amount.StringFixed(2), Active: i.Active}
}

// MonthSummary is the totals of a Month as the API shows them.
type MonthSummary struct {
	Month               string `json:"month"`
	Income              string `json:"income"`
	Expense             string `json:"expense"`
	Spending            string `json:"spending"`
	Leftover            string `json:"leftover"`
	FixedCostUnrecorded string `json:"fixedCostUnrecorded"`
}

// NewMonthSummary maps the totals of m to their DTO.
func NewMonthSummary(m valueobject.Month, s monthcalc.Summary) MonthSummary {
	amount := func(satang *big.Int) string { return money.FromSatang(satang).StringFixed(2) }
	return MonthSummary{
		Month:               m.String(),
		Income:              amount(s.Income),
		Expense:             amount(s.Expense),
		Spending:            amount(s.Spending),
		Leftover:            amount(s.Leftover),
		FixedCostUnrecorded: amount(s.FixedCostUnrecorded),
	}
}
