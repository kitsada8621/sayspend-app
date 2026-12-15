package response

import (
	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"
)

// Occurrence is an Occurrence as the API shows it.
type Occurrence struct {
	FixedCostID       string `json:"fixedCostId"`
	Name              string `json:"name"`
	Month             string `json:"month"`
	Amount            string `json:"amount"`
	Recorded          bool   `json:"recorded"`
	ExpenseID         string `json:"expenseId,omitempty"`
	Paid              bool   `json:"paid"`
	InstallmentNumber *int   `json:"installmentNumber,omitempty"`
	InstallmentCount  *int   `json:"installmentCount,omitempty"`
}

// NewOccurrence maps an Occurrence to its DTO.
func NewOccurrence(o monthcalc.Occurrence) Occurrence {
	return Occurrence{
		FixedCostID:       o.FixedCostID,
		Name:              o.Name,
		Month:             o.Month.String(),
		Amount:            money.FromSatang(o.Amount).StringFixed(2),
		Recorded:          o.Recorded,
		ExpenseID:         o.ExpenseID,
		Paid:              o.Paid,
		InstallmentNumber: o.InstallmentNumber,
		InstallmentCount:  o.InstallmentCount,
	}
}
