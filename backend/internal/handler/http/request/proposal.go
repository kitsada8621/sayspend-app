package request

import (
	"bytes"
	"encoding/json"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/usecase/proposal"
)

// ConfirmProposal is the body of POST /proposals/{id}/confirm. After and NewCategory carry
// what the User changed in the form.
type ConfirmProposal struct {
	// SecondConfirmation is for deletes.
	SecondConfirmation bool            `json:"secondConfirmation"`
	After              json.RawMessage `json:"after"`
	NewCategory        *Label          `json:"newCategory"`
}

// Validate passes: what After may hold depends on the Proposal. See Edit.
func (ConfirmProposal) Validate() []domain.FieldError { return nil }

// Edit reads After as the input of the entity of the Proposal. It is nil without one.
func (b ConfirmProposal) Edit(of, action string) (*proposal.Edit, error) {
	// A delete has nothing to edit.
	if action == entity.ActionDelete && len(b.After) > 0 {
		return nil, &domain.Error{Code: domain.CodeBadRequest}
	}
	if len(b.After) == 0 || string(b.After) == "null" {
		if b.NewCategory != nil {
			return nil, &domain.Error{Code: domain.CodeBadRequest}
		}
		return nil, nil
	}
	// Only an Expense comes with a new Category.
	if b.NewCategory != nil && of != entity.ProposalExpense {
		return nil, &domain.Error{Code: domain.CodeBadRequest}
	}

	switch of {
	case entity.ProposalCategory, entity.ProposalPaymentMethod:
		var label Label
		if err := decodeAfter(b.After, &label); err != nil {
			return nil, err
		}
		return &proposal.Edit{Name: label.Name}, nil
	case entity.ProposalFixedCost:
		var body FixedCost
		if err := decodeAfter(b.After, &body); err != nil {
			return nil, err
		}
		input := body.Input()
		return &proposal.Edit{FixedCost: &input}, nil
	case entity.ProposalIncome:
		var body Income
		if err := decodeAfter(b.After, &body); err != nil {
			return nil, err
		}
		changes := body.Changes()
		return &proposal.Edit{Income: &changes}, nil
	case entity.ProposalOccurrence:
		var body OccurrencePatch
		if err := decodeAfter(b.After, &body); err != nil {
			return nil, err
		}
		changes := body.Changes()
		return &proposal.Edit{Occurrence: &changes}, nil
	}

	var body Expense
	if err := decodeAfter(b.After, &body); err != nil {
		return nil, err
	}
	input := body.Input()
	edit := &proposal.Edit{Expense: &input}
	if b.NewCategory != nil {
		var fields []domain.FieldError
		for _, field := range b.NewCategory.Validate() {
			fields = append(fields, domain.FieldError{Field: "newCategory." + field.Field, Rule: field.Rule})
		}
		// A new Category and an existing one cannot both be meant.
		if input.CategoryID != "" {
			fields = append(fields, domain.FieldError{Field: "after.categoryId", Rule: "invalidValue"})
		}
		if len(fields) > 0 {
			return nil, &domain.Error{Code: domain.CodeValidation, Fields: fields}
		}
		edit.NewCategory = b.NewCategory.Name
	}
	return edit, nil
}

func decodeAfter(raw []byte, into interface{ Validate() []domain.FieldError }) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(into); err != nil {
		return &domain.Error{Code: domain.CodeBadRequest}
	}
	fields := into.Validate()
	if len(fields) == 0 {
		return nil
	}
	for i := range fields {
		fields[i].Field = "after." + fields[i].Field
	}
	return &domain.Error{Code: domain.CodeValidation, Fields: fields}
}
