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
	After                      any              `json:"after"`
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

// NewProposal maps a Proposal to its DTO.
func NewProposal(p entity.Proposal) Proposal {
	card := Proposal{ID: p.ID, Entity: p.Entity, Action: p.Action, Status: p.Status}
	if p.ResolvedAt != nil {
		at := p.ResolvedAt.UTC()
		card.ResolvedAt = &at
	}
	if p.NewCategory != "" {
		card.NewCategory = &proposedName{Name: p.NewCategory}
	}
	label := func(l *entity.Label) (*Label, string) {
		if l == nil {
			return nil, ""
		}
		mapped := NewLabel(*l)
		return &mapped, l.ID
	}
	var before any
	if p.Entity == entity.ProposalCategory {
		card.After = proposedName{Name: p.After.Name}
		if p.Before != nil {
			before = proposedName{Name: p.Before.Name}
		}
	} else {
		_, categoryID := label(p.After.Category)
		_, methodID := label(p.After.PaymentMethod)
		card.After = expenseAfter{
			Name: p.After.Name, Amount: p.After.Amount.StringFixed(2), Date: p.After.Date.Format(time.DateOnly),
			CategoryID: categoryID, PaymentMethodID: methodID, Paid: p.After.Paid, Note: p.After.Note,
		}
		if b := p.Before; b != nil {
			category, _ := label(b.Category)
			method, _ := label(b.PaymentMethod)
			before = expenseBefore{
				Name: b.Name, Amount: b.Amount.StringFixed(2), Date: b.Date.Format(time.DateOnly),
				Category: category, PaymentMethod: method, Paid: b.Paid, Note: b.Note,
			}
		}
	}
	if before != nil {
		card.Targets = []ProposalTarget{{ID: p.TargetID, Before: before}}
	}
	return card
}
