package response

import (
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// Proposal is a confirmation card as the API shows it.
type Proposal struct {
	ID                         string           `json:"id"`
	Entity                     string           `json:"entity"`
	Action                     string           `json:"action"`
	Status                     string           `json:"status"`
	RequiresSecondConfirmation bool             `json:"requiresSecondConfirmation"`
	Targets                    []ProposalTarget `json:"targets,omitempty"`
	After                      any              `json:"after,omitempty"`
	NewCategory                *proposedName    `json:"newCategory,omitempty"`
	ResolvedAt                 *time.Time       `json:"resolvedAt,omitempty"`
}

// ProposalTarget is a record a Proposal changes, with what it said.
type ProposalTarget struct {
	ID     string `json:"id"`
	Before any    `json:"before"`
}

type proposedName struct {
	Name string `json:"name"`
}

// The values before a change name their labels; those after have the shape of the input.
type expenseBefore struct {
	Name          string `json:"name"`
	Amount        string `json:"amount"`
	Date          string `json:"date"`
	Category      *Label `json:"category,omitempty"`
	PaymentMethod *Label `json:"paymentMethod,omitempty"`
	Paid          bool   `json:"paid"`
	Note          string `json:"note,omitempty"`
}

type expenseAfter struct {
	Name            string `json:"name"`
	Amount          string `json:"amount"`
	Date            string `json:"date"`
	CategoryID      string `json:"categoryId,omitempty"`
	PaymentMethodID string `json:"paymentMethodId,omitempty"`
	Paid            bool   `json:"paid"`
	Note            string `json:"note,omitempty"`
}

type fixedCostValues struct {
	Name             string `json:"name"`
	Amount           string `json:"amount"`
	InstallmentCount *int   `json:"installmentCount,omitempty"`
}

type incomeValues struct {
	Name   string `json:"name"`
	Amount string `json:"amount"`
}

// The values before an Occurrence change say which Occurrence it is.
type occurrenceBefore struct {
	Name            string `json:"name"`
	Month           string `json:"month"`
	EstimatedAmount string `json:"estimatedAmount"`
	ActualAmount    string `json:"actualAmount,omitempty"`
	Paid            bool   `json:"paid"`
}

// Without an actual amount the estimate counts.
type occurrenceAfter struct {
	ActualAmount string `json:"actualAmount,omitempty"`
	Paid         bool   `json:"paid"`
}

// recordValues maps the fields of a record other than an Expense.
func recordValues(kind string, v entity.ProposedValues, before bool) any {
	actual := ""
	if v.ActualAmount != nil {
		actual = v.ActualAmount.StringFixed(2)
	}
	switch kind {
	case entity.ProposalFixedCost:
		return fixedCostValues{Name: v.Name, Amount: v.Amount.StringFixed(2), InstallmentCount: v.InstallmentCount}
	case entity.ProposalIncome:
		return incomeValues{Name: v.Name, Amount: v.Amount.StringFixed(2)}
	case entity.ProposalOccurrence:
		if before {
			return occurrenceBefore{
				Name: v.Name, Month: v.Month.String(), EstimatedAmount: v.Amount.StringFixed(2),
				ActualAmount: actual, Paid: v.Paid,
			}
		}
		return occurrenceAfter{ActualAmount: actual, Paid: v.Paid}
	}
	return proposedName{Name: v.Name}
}

func labelOf(l *entity.Label) (*Label, string) {
	if l == nil {
		return nil, ""
	}
	mapped := NewLabel(*l)
	return &mapped, l.ID
}

func expenseValuesBefore(v entity.ProposedValues) expenseBefore {
	category, _ := labelOf(v.Category)
	method, _ := labelOf(v.PaymentMethod)
	return expenseBefore{
		Name: v.Name, Amount: v.Amount.StringFixed(2), Date: v.Date.Format(time.DateOnly),
		Category: category, PaymentMethod: method, Paid: v.Paid, Note: v.Note,
	}
}

// NewProposal maps a Proposal to its DTO.
func NewProposal(p entity.Proposal) Proposal {
	card := Proposal{ID: p.ID, Entity: p.Entity, Action: p.Action, Status: p.Status}
	card.RequiresSecondConfirmation = p.RequiresSecondConfirmation()
	if p.ResolvedAt != nil {
		at := p.ResolvedAt.UTC()
		card.ResolvedAt = &at
	}
	if p.NewCategory != "" {
		card.NewCategory = &proposedName{Name: p.NewCategory}
	}
	if p.Action == entity.ActionDelete {
		for _, t := range p.Deletes {
			id, before := t.ID, any(nil)
			if p.Entity == entity.ProposalExpense {
				before = expenseValuesBefore(t.Values)
			} else {
				before = recordValues(p.Entity, t.Values, true)
			}
			if p.Entity == entity.ProposalOccurrence {
				id += ":" + t.Values.Month.String()
			}
			card.Targets = append(card.Targets, ProposalTarget{ID: id, Before: before})
		}
		return card
	}
	var before any
	targetID := p.TargetID
	if p.Entity != entity.ProposalExpense {
		card.After = recordValues(p.Entity, p.After, false)
		if p.Before != nil {
			before = recordValues(p.Entity, *p.Before, true)
		}
		if p.Entity == entity.ProposalOccurrence {
			targetID += ":" + p.After.Month.String()
		}
	} else {
		_, categoryID := labelOf(p.After.Category)
		_, methodID := labelOf(p.After.PaymentMethod)
		card.After = expenseAfter{
			Name: p.After.Name, Amount: p.After.Amount.StringFixed(2), Date: p.After.Date.Format(time.DateOnly),
			CategoryID: categoryID, PaymentMethodID: methodID, Paid: p.After.Paid, Note: p.After.Note,
		}
		if p.Before != nil {
			before = expenseValuesBefore(*p.Before)
		}
	}
	if before != nil {
		card.Targets = []ProposalTarget{{ID: targetID, Before: before}}
	}
	return card
}
