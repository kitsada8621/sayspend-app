package response

import (
	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"
)

// Occurrence is an Occurrence as the API shows it.
type Occurrence struct {
	FixedCostID           string  `json:"fixedCostId"`
	Name                  string  `json:"name"`
	Month                 string  `json:"month"`
	EstimatedAmount       string  `json:"estimatedAmount"`
	ActualAmount          *string `json:"actualAmount,omitempty"`
	EffectiveAmount       string  `json:"effectiveAmount"`
	Paid                  bool    `json:"paid"`
	InstallmentNumber     *int    `json:"installmentNumber,omitempty"`
	InstallmentCount      *int    `json:"installmentCount,omitempty"`
	InstallmentsPaid      int     `json:"installmentsPaid"`
	InstallmentsRemaining *int    `json:"installmentsRemaining,omitempty"`
}

// NewOccurrence maps an Occurrence to its DTO.
func NewOccurrence(o monthcalc.Occurrence) Occurrence {
	dto := Occurrence{
		FixedCostID:           o.FixedCostID,
		Name:                  o.Name,
		Month:                 o.Month.String(),
		EstimatedAmount:       money.FromSatang(o.Estimated).StringFixed(2),
		EffectiveAmount:       money.FromSatang(o.Effective()).StringFixed(2),
		Paid:                  o.Paid,
		InstallmentNumber:     o.InstallmentNumber,
		InstallmentCount:      o.InstallmentCount,
		InstallmentsPaid:      o.InstallmentsPaid,
		InstallmentsRemaining: o.InstallmentsRemaining,
	}
	if o.Actual != nil {
		actual := money.FromSatang(o.Actual).StringFixed(2)
		dto.ActualAmount = &actual
	}
	return dto
}
