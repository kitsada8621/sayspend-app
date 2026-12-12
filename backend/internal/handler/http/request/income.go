package request

import (
	"strings"
	"unicode"

	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
	"github.com/kitsada8621/sayspend-app/internal/usecase/income"
)

// Income is the body of POST /incomes.
type Income struct {
	Name   string `json:"name"`
	Amount string `json:"amount"`
}

// Validate returns one error per invalid field.
func (i Income) Validate() []domain.FieldError {
	return IncomePatch{Name: &i.Name, Amount: &i.Amount}.Validate()
}

// Changes is the body as the use case takes it. It is meaningful only after Validate passed.
func (i Income) Changes() income.Changes {
	return IncomePatch{Name: &i.Name, Amount: &i.Amount}.Changes()
}

// IncomePatch is the body of PATCH /incomes/{id}. At least one field is given.
type IncomePatch struct {
	Name   *string `json:"name"`
	Amount *string `json:"amount"`
}

// Validate returns one error per invalid field.
func (p IncomePatch) Validate() []domain.FieldError {
	if p.Name == nil && p.Amount == nil {
		return []domain.FieldError{{Field: "name", Rule: "required"}}
	}
	return nameAndAmountFields(p.Name, p.Amount, entity.MaxIncomeNameLength)
}

// nameAndAmountFields checks those of the two that are given, for an Income or a Fixed Cost.
func nameAndAmountFields(name, amount *string, maxNameLength int) []domain.FieldError {
	var fields []domain.FieldError
	fail := func(field, rule string) {
		if rule != "" {
			fields = append(fields, domain.FieldError{Field: field, Rule: rule})
		}
	}
	if name != nil {
		fail("name", textRule(strings.TrimSpace(*name), maxNameLength, unicode.IsControl))
	}
	if amount != nil {
		switch _, ok := money.Parse(*amount); {
		case *amount == "":
			fail("amount", "required")
		case !ok:
			fail("amount", "money")
		}
	}
	return fields
}

// Changes is the body as the use case takes it. It is meaningful only after Validate passed.
func (p IncomePatch) Changes() income.Changes {
	var changes income.Changes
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

// Active is the body of PUT /incomes/{id}/active and /fixed-costs/{id}/active.
type Active struct {
	Active *bool `json:"active"`
}

// Validate returns one error per invalid field.
func (a Active) Validate() []domain.FieldError {
	if a.Active == nil {
		return []domain.FieldError{{Field: "active", Rule: "required"}}
	}
	return nil
}

// RecurringList is the query of GET /incomes and GET /fixed-costs.
type RecurringList struct {
	Paging
	// Active is nil to keep both.
	Active *bool
}

// ParseRecurringList reads and validates the query of GET /incomes and GET /fixed-costs.
func ParseRecurringList(c fiber.Ctx) (RecurringList, error) {
	page, fields := readPage(c)
	query := RecurringList{Paging: page}
	switch c.Query("active") {
	case "":
	case "true", "false":
		active := c.Query("active") == "true"
		query.Active = &active
	default:
		fields = append(fields, domain.FieldError{Field: "active", Rule: "invalidValue"})
	}
	if len(fields) > 0 {
		return RecurringList{}, &domain.Error{Code: domain.CodeValidation, Fields: fields}
	}
	return query, nil
}

// MonthParam reads the month of the path.
func MonthParam(c fiber.Ctx) (valueobject.Month, error) {
	return parseMonth(c.Params("month"))
}

// MonthQuery reads the month of the query, which may be left out.
func MonthQuery(c fiber.Ctx) (*valueobject.Month, error) {
	raw := c.Query("month")
	if raw == "" {
		return nil, nil
	}
	month, err := parseMonth(raw)
	if err != nil {
		return nil, err
	}
	return &month, nil
}

func parseMonth(text string) (valueobject.Month, error) {
	month, ok := valueobject.ParseMonth(text)
	if !ok {
		return valueobject.Month{}, &domain.Error{
			Code:   domain.CodeValidation,
			Fields: []domain.FieldError{{Field: "month", Rule: "invalidValue"}},
		}
	}
	return month, nil
}
