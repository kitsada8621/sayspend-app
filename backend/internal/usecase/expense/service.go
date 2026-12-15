// Package expense lets a User record and browse their Expenses.
package expense

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// Service manages Expenses. userID is always the authenticated User.
type Service struct {
	expenses Repository
	clock    valueobject.Clock
}

// NewService wires the use case.
func NewService(expenses Repository, clock valueobject.Clock) *Service {
	return &Service{expenses: expenses, clock: clock}
}

// Query is a page of the list. Without a Month and without a range it means the current Month.
type Query struct {
	Filter
	Month    *valueobject.Month
	Page     int
	PageSize int
}

// Result is one page of the list, with the count and total of everything filtered.
type Result struct {
	Expenses    []entity.Expense
	TotalItems  int
	TotalAmount decimal.Decimal
}

// List returns one page of the User's Expenses.
func (s *Service) List(ctx context.Context, userID string, query Query) (Result, error) {
	month := query.Month
	if month == nil && query.From.IsZero() && query.To.IsZero() {
		current := s.clock.CurrentMonth()
		month = &current
	}
	filter := query.Filter
	if month != nil {
		filter.From, filter.To = month.Days()
	}
	expenses, total, amount, err := s.expenses.List(ctx, userID, filter, (query.Page-1)*query.PageSize, query.PageSize)
	if err != nil {
		return Result{}, fmt.Errorf("list expenses: %w", err)
	}
	return Result{Expenses: expenses, TotalItems: total, TotalAmount: amount}, nil
}

// Get returns one Expense of the User.
func (s *Service) Get(ctx context.Context, userID, id string) (entity.Expense, error) {
	found, ok, err := s.expenses.Find(ctx, userID, id)
	if err != nil {
		return entity.Expense{}, fmt.Errorf("find expense: %w", err)
	}
	if !ok {
		return entity.Expense{}, notFound()
	}
	return found, nil
}

// Create records an Expense.
func (s *Service) Create(ctx context.Context, userID string, input Input) (entity.Expense, error) {
	id, err := s.expenses.Create(ctx, userID, input)
	if err != nil {
		return entity.Expense{}, writeError("create expense", err)
	}
	return s.Get(ctx, userID, id)
}

// Update replaces what an Expense of the User says.
func (s *Service) Update(ctx context.Context, userID, id string, input Input) (entity.Expense, error) {
	found, err := s.expenses.Update(ctx, userID, id, input)
	if err != nil {
		return entity.Expense{}, writeError("update expense", err)
	}
	if !found {
		return entity.Expense{}, notFound()
	}
	return s.Get(ctx, userID, id)
}

// Delete permanently removes an Expense of the User.
func (s *Service) Delete(ctx context.Context, userID, id string) error {
	found, err := s.expenses.Delete(ctx, userID, id)
	if err != nil {
		return fmt.Errorf("delete expense: %w", err)
	}
	if !found {
		return notFound()
	}
	return nil
}

// OccurrenceItem is one Occurrence to record. A nil Amount takes the amount of the Occurrence.
type OccurrenceItem struct {
	FixedCostID string
	Amount      *decimal.Decimal
	Paid        bool
	Note        string
}

// RecordOccurrences records the Occurrences of m of several Fixed Costs as Expenses dated
// date, all or none. An Expense counts in the Month of its date, whatever m is.
func (s *Service) RecordOccurrences(ctx context.Context, userID string, m valueobject.Month, date time.Time,
	items []OccurrenceItem) ([]entity.Expense, error) {
	ids := make([]string, len(items))
	for i, item := range items {
		ids[i] = strings.ToLower(item.FixedCostID)
	}
	created, found, err := s.expenses.RecordOccurrences(ctx, userID, m, date, ids,
		func(active []monthcalc.FixedCost) ([]OccurrenceExpense, error) {
			occurrences := make(map[string]monthcalc.Occurrence, len(active))
			for _, o := range monthcalc.Occurrences(m, active) {
				occurrences[o.FixedCostID] = o
			}
			planned := make([]OccurrenceExpense, len(items))
			for i, item := range items {
				o, ok := occurrences[ids[i]]
				switch {
				case !ok:
					return nil, &domain.Error{Code: domain.CodeBusinessRule, Reason: "no_occurrence"}
				case o.Recorded:
					return nil, &domain.Error{Code: domain.CodeConflict, Reason: "occurrence_recorded"}
				}
				amount := money.FromSatang(o.Amount)
				if item.Amount != nil {
					amount = *item.Amount
				}
				planned[i] = OccurrenceExpense{FixedCostID: ids[i], Amount: amount, Paid: item.Paid, Note: item.Note}
			}
			return planned, nil
		})
	if err != nil {
		return nil, fmt.Errorf("record occurrences: %w", err)
	}
	if !found {
		return nil, notFound()
	}
	return created, nil
}

// Another User's Expense looks the same as none.
func notFound() error { return &domain.Error{Code: domain.CodeNotFound} }

func writeError(action string, err error) error {
	if rule := domain.UnknownLabelError(err); rule != nil {
		return rule
	}
	return fmt.Errorf("%s: %w", action, err)
}
