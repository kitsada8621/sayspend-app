// Package expense lets a User record and browse their Expenses.
package expense

import (
	"context"
	"errors"
	"fmt"

	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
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

// Another User's Expense looks the same as none.
func notFound() error { return &domain.Error{Code: domain.CodeNotFound} }

func writeError(action string, err error) error {
	switch {
	case errors.Is(err, domain.ErrUnknownCategory):
		return &domain.Error{Code: domain.CodeBusinessRule, Reason: "unknown_category"}
	case errors.Is(err, domain.ErrUnknownPaymentMethod):
		return &domain.Error{Code: domain.CodeBusinessRule, Reason: "unknown_payment_method"}
	}
	return fmt.Errorf("%s: %w", action, err)
}
