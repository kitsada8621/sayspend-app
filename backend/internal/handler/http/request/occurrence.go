package request

import (
	"fmt"
	"strings"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
	"github.com/kitsada8621/sayspend-app/internal/usecase/expense"
)

// The most Occurrences one request records.
const maxOccurrenceItems = 50

// OccurrenceItem is one Occurrence to record.
type OccurrenceItem struct {
	FixedCostID string  `json:"fixedCostId"`
	Amount      *string `json:"amount"`
	Paid        *bool   `json:"paid"`
	Note        *string `json:"note"`
}

// RecordOccurrences is the body of POST /expenses/from-occurrences.
type RecordOccurrences struct {
	Month string           `json:"month"`
	Date  string           `json:"date"`
	Items []OccurrenceItem `json:"items"`
}

// Validate returns one error per invalid field.
func (r RecordOccurrences) Validate() []domain.FieldError {
	_, _, _, fields := r.parse()
	return fields
}

// Recording is the body as the use case takes it. It is meaningful only after Validate passed.
func (r RecordOccurrences) Recording() (valueobject.Month, time.Time, []expense.OccurrenceItem) {
	month, date, items, _ := r.parse()
	return month, date, items
}

func (r RecordOccurrences) parse() (valueobject.Month, time.Time, []expense.OccurrenceItem, []domain.FieldError) {
	var fields []domain.FieldError
	fail := func(field, rule string) {
		if rule != "" {
			fields = append(fields, domain.FieldError{Field: field, Rule: rule})
		}
	}

	month, ok := valueobject.ParseMonth(r.Month)
	switch {
	case r.Month == "":
		fail("month", "required")
	case !ok:
		fail("month", "invalidValue")
	}
	date, ok := parseDate(r.Date)
	switch {
	case r.Date == "":
		fail("date", "required")
	case !ok:
		fail("date", "invalidValue")
	}

	if len(r.Items) == 0 {
		fail("items", "required")
	}
	if len(r.Items) > maxOccurrenceItems {
		fail("items", "invalidValue")
		return month, date, nil, fields
	}
	items := make([]expense.OccurrenceItem, len(r.Items))
	seen := make(map[string]bool, len(r.Items))
	for i, in := range r.Items {
		field := func(name string) string { return fmt.Sprintf("items[%d].%s", i, name) }
		id := strings.ToLower(in.FixedCostID)
		switch {
		case in.FixedCostID == "":
			fail(field("fixedCostId"), "required")
		case !uuidShape.MatchString(id):
			fail(field("fixedCostId"), "invalidValue")
		case seen[id]:
			fail(field("fixedCostId"), "duplicate")
		}
		seen[id] = true
		item := expense.OccurrenceItem{FixedCostID: id, Paid: in.Paid == nil || *in.Paid}
		if in.Amount != nil {
			amount, ok := money.Parse(*in.Amount)
			if !ok {
				fail(field("amount"), "money")
			}
			item.Amount = &amount
		}
		if in.Note != nil {
			item.Note = strings.TrimSpace(*in.Note)
		}
		if item.Note != "" {
			fail(field("note"), domain.MultilineRule(item.Note, entity.MaxExpenseNoteLength))
		}
		items[i] = item
	}
	return month, date, items, fields
}
