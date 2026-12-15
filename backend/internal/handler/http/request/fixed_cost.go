package request

import (
	"encoding/json"
	"strings"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/usecase/fixedcost"
)

// FixedCost is the body of POST /fixed-costs.
type FixedCost struct {
	Name             string  `json:"name"`
	Amount           string  `json:"amount"`
	InstallmentCount *int    `json:"installmentCount"`
	CategoryID       *string `json:"categoryId"`
	PaymentMethodID  *string `json:"paymentMethodId"`
}

func (f FixedCost) patch() FixedCostPatch {
	return FixedCostPatch{
		Name:             &f.Name,
		Amount:           &f.Amount,
		InstallmentCount: OptionalInt{Given: true, Value: f.InstallmentCount},
		CategoryID:       OptionalString{Given: true, Value: f.CategoryID},
		PaymentMethodID:  OptionalString{Given: true, Value: f.PaymentMethodID},
	}
}

// Validate returns one error per invalid field.
func (f FixedCost) Validate() []domain.FieldError { return f.patch().Validate() }

// Input is the body as the use case takes it. It is meaningful only after Validate passed.
func (f FixedCost) Input() fixedcost.Input {
	changes := f.patch().Changes()
	return fixedcost.Input{
		Name:             *changes.Name,
		Amount:           *changes.Amount,
		InstallmentCount: changes.InstallmentCount,
		CategoryID:       changes.CategoryID,
		PaymentMethodID:  changes.PaymentMethodID,
	}
}

// OptionalInt tells a field that is absent from one that is null.
type OptionalInt struct {
	Given bool
	Value *int
}

// UnmarshalJSON runs only for a field that is in the body.
func (o *OptionalInt) UnmarshalJSON(data []byte) error {
	o.Given = true
	return json.Unmarshal(data, &o.Value)
}

// FixedCostPatch is the body of PATCH /fixed-costs/{id}. At least one field is given.
type FixedCostPatch struct {
	Name             *string        `json:"name"`
	Amount           *string        `json:"amount"`
	InstallmentCount OptionalInt    `json:"installmentCount"`
	CategoryID       OptionalString `json:"categoryId"`
	PaymentMethodID  OptionalString `json:"paymentMethodId"`
}

// Validate returns one error per invalid field.
func (p FixedCostPatch) Validate() []domain.FieldError {
	if p.Name == nil && p.Amount == nil && !p.InstallmentCount.Given && !p.CategoryID.Given && !p.PaymentMethodID.Given {
		return []domain.FieldError{{Field: "name", Rule: "required"}}
	}
	fields := nameAndAmountFields(p.Name, p.Amount, entity.MaxFixedCostNameLength)
	if count := p.InstallmentCount.Value; count != nil && (*count < 1 || *count > entity.MaxInstallmentCount) {
		fields = append(fields, domain.FieldError{Field: "installmentCount", Rule: "invalidValue"})
	}
	for _, label := range []struct {
		field string
		id    *string
	}{{"categoryId", p.CategoryID.Value}, {"paymentMethodId", p.PaymentMethodID.Value}} {
		if label.id != nil && !uuidShape.MatchString(strings.ToLower(*label.id)) {
			fields = append(fields, domain.FieldError{Field: label.field, Rule: "invalidValue"})
		}
	}
	return fields
}

// Changes is the body as the use case takes it. It is meaningful only after Validate passed.
func (p FixedCostPatch) Changes() fixedcost.Changes {
	changes := fixedcost.Changes{SetInstallmentCount: p.InstallmentCount.Given, InstallmentCount: p.InstallmentCount.Value}
	changes.SetCategory, changes.CategoryID = p.CategoryID.Given, labelID(p.CategoryID.Value)
	changes.SetPaymentMethod, changes.PaymentMethodID = p.PaymentMethodID.Given, labelID(p.PaymentMethodID.Value)
	if p.Name != nil {
		name := strings.TrimSpace(*p.Name)
		changes.Name = &name
	}
	if p.Amount != nil {
		amount, _ := money.Parse(*p.Amount)
		changes.Amount = &amount
	}
	return changes
}

// labelID is the id of a label that was given, empty for none.
func labelID(id *string) string {
	if id == nil {
		return ""
	}
	return strings.ToLower(*id)
}

// OptionalString tells a field that is absent from one that is null.
type OptionalString struct {
	Given bool
	Value *string
}

// UnmarshalJSON runs only for a field that is in the body.
func (o *OptionalString) UnmarshalJSON(data []byte) error {
	o.Given = true
	return json.Unmarshal(data, &o.Value)
}

// OccurrencePatch is the body of PATCH /fixed-costs/{id}/occurrences/{month}. At least one
// field is given.
type OccurrencePatch struct {
	ActualAmount OptionalString `json:"actualAmount"`
	Paid         *bool          `json:"paid"`
}

// Validate returns one error per invalid field.
func (p OccurrencePatch) Validate() []domain.FieldError {
	if !p.ActualAmount.Given && p.Paid == nil {
		return []domain.FieldError{{Field: "paid", Rule: "required"}}
	}
	if amount := p.ActualAmount.Value; amount != nil {
		if _, ok := money.Parse(*amount); !ok {
			return []domain.FieldError{{Field: "actualAmount", Rule: "money"}}
		}
	}
	return nil
}

// Changes is the body as the use case takes it. It is meaningful only after Validate passed.
func (p OccurrencePatch) Changes() fixedcost.OccurrenceChanges {
	changes := fixedcost.OccurrenceChanges{SetActualAmount: p.ActualAmount.Given, Paid: p.Paid}
	if p.ActualAmount.Value != nil {
		amount, _ := money.Parse(*p.ActualAmount.Value)
		changes.ActualAmount = &amount
	}
	return changes
}
