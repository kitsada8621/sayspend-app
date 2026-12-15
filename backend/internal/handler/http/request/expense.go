package request

import (
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
	"github.com/kitsada8621/sayspend-app/internal/usecase/expense"
)

// Stands for "without a label" in a filter.
const noLabel = "none"

// The most values one label filter takes.
const maxLabelFilters = 50

// Expense is the body that creates or replaces an Expense.
type Expense struct {
	Name            string  `json:"name"`
	Amount          string  `json:"amount"`
	Date            string  `json:"date"`
	CategoryID      *string `json:"categoryId"`
	PaymentMethodID *string `json:"paymentMethodId"`
	Paid            bool    `json:"paid"`
	Note            *string `json:"note"`
}

// Validate returns one error per invalid field.
func (e Expense) Validate() []domain.FieldError {
	_, fields := e.parse()
	return fields
}

// Input is the body as the use case takes it. It is meaningful only after Validate passed.
func (e Expense) Input() expense.Input {
	input, _ := e.parse()
	return input
}

func (e Expense) parse() (expense.Input, []domain.FieldError) {
	var fields []domain.FieldError
	fail := func(field, rule string) {
		if rule != "" {
			fields = append(fields, domain.FieldError{Field: field, Rule: rule})
		}
	}
	input := expense.Input{Name: strings.TrimSpace(e.Name), Paid: e.Paid}

	fail("name", domain.TextRule(input.Name, entity.MaxExpenseNameLength))

	amount, ok := money.Parse(e.Amount)
	input.Amount = amount
	switch {
	case e.Amount == "":
		fail("amount", "required")
	case !ok:
		fail("amount", "money")
	}

	date, ok := parseDate(e.Date)
	input.Date = date
	switch {
	case e.Date == "":
		fail("date", "required")
	case !ok:
		fail("date", "invalidValue")
	}

	labelID := func(field string, value *string) string {
		if value == nil {
			return ""
		}
		id := strings.ToLower(*value)
		if !uuidShape.MatchString(id) {
			fail(field, "invalidValue")
		}
		return id
	}
	input.CategoryID = labelID("categoryId", e.CategoryID)
	input.PaymentMethodID = labelID("paymentMethodId", e.PaymentMethodID)

	if e.Note != nil {
		input.Note = strings.TrimSpace(*e.Note)
	}
	if input.Note != "" {
		fail("note", domain.MultilineRule(input.Note, entity.MaxExpenseNoteLength))
	}
	return input, fields
}

// parseDate reads YYYY-MM-DD. The database has no year 0.
func parseDate(text string) (time.Time, bool) {
	date, err := time.Parse(time.DateOnly, text)
	return date, err == nil && date.Year() >= 1
}

// ParseExpenseList reads and validates the query of GET /expenses.
func ParseExpenseList(c fiber.Ctx) (expense.Query, error) {
	page, fields := readPage(c)
	query := expense.Query{Page: page.Page, PageSize: page.PageSize}
	fail := func(field string) {
		fields = append(fields, domain.FieldError{Field: field, Rule: "invalidValue"})
	}

	date := func(name string) time.Time {
		raw := c.Query(name)
		if raw == "" {
			return time.Time{}
		}
		value, ok := parseDate(raw)
		if !ok {
			fail(name)
		}
		return value
	}
	query.From, query.To = date("from"), date("to")
	if !query.From.IsZero() && !query.To.IsZero() && query.To.Before(query.From) {
		fail("to")
	}
	if raw := c.Query("month"); raw != "" {
		month, ok := valueobject.ParseMonth(raw)
		// A Month and a range are two ways to say the same thing.
		if !ok || c.Query("from") != "" || c.Query("to") != "" {
			fail("month")
		}
		query.Month = &month
	}

	label := func(name string) expense.LabelFilter {
		var filter expense.LabelFilter
		values := c.RequestCtx().QueryArgs().PeekMulti(name)
		if len(values) > maxLabelFilters {
			fail(name)
			return filter
		}
		for _, value := range values {
			raw := strings.ToLower(string(value))
			switch {
			case raw == "":
			case raw == noLabel:
				filter.None = true
			case !uuidShape.MatchString(raw):
				fail(name)
			default:
				filter.IDs = append(filter.IDs, raw)
			}
		}
		return filter
	}
	query.Category = label("categoryId")
	query.PaymentMethod = label("paymentMethodId")

	if raw := c.Query("paid"); raw != "" {
		paid, err := strconv.ParseBool(raw)
		if err != nil || (raw != "true" && raw != "false") {
			fail("paid")
		}
		query.Paid = &paid
	}

	if len(fields) > 0 {
		return expense.Query{}, &domain.Error{Code: domain.CodeValidation, Fields: fields}
	}
	return query, nil
}
