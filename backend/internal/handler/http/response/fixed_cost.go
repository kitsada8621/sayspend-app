package response

import "github.com/kitsada8621/sayspend-app/internal/usecase/fixedcost"

// FixedCost is a Fixed Cost as the API shows it.
type FixedCost struct {
	ID                    string `json:"id"`
	Name                  string `json:"name"`
	Amount                string `json:"amount"`
	Active                bool   `json:"active"`
	InstallmentCount      *int   `json:"installmentCount,omitempty"`
	InstallmentsPaid      int    `json:"installmentsPaid"`
	InstallmentsRemaining *int   `json:"installmentsRemaining,omitempty"`
	CreatedMonth          string `json:"createdMonth"`
}

// NewFixedCost maps a Fixed Cost to its DTO.
func NewFixedCost(f fixedcost.FixedCost) FixedCost {
	return FixedCost{
		ID:                    f.ID,
		Name:                  f.Name,
		Amount:                f.Amount.StringFixed(2),
		Active:                f.Active,
		InstallmentCount:      f.InstallmentCount,
		InstallmentsPaid:      f.InstallmentsPaid,
		InstallmentsRemaining: f.InstallmentsRemaining,
		CreatedMonth:          f.CreatedMonth.String(),
	}
}
