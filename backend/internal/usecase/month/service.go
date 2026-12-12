// Package month totals a Month of a User.
package month

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// Incomes reads the Incomes of a User.
type Incomes interface {
	// InMonth returns what is Active in m, deleted Incomes included.
	InMonth(ctx context.Context, userID string, m valueobject.Month) ([]*monthcalc.Recurring, error)
}

// FixedCosts reads the Fixed Costs of a User.
type FixedCosts interface {
	// InMonth returns what is Active in m, deleted Fixed Costs included.
	InMonth(ctx context.Context, userID string, m valueobject.Month) ([]*monthcalc.Recurring, error)
}

// Expenses reads the Expenses of a User.
type Expenses interface {
	// Total adds up the Expenses dated from the first day to the last.
	Total(ctx context.Context, userID string, from, to time.Time) (decimal.Decimal, error)
}

// Service totals Months. userID is always the authenticated User.
type Service struct {
	incomes    Incomes
	fixedCosts FixedCosts
	expenses   Expenses
}

// NewService wires the use case.
func NewService(incomes Incomes, fixedCosts FixedCosts, expenses Expenses) *Service {
	return &Service{incomes: incomes, fixedCosts: fixedCosts, expenses: expenses}
}

// Summary computes the totals of m. Nothing of it is stored.
func (s *Service) Summary(ctx context.Context, userID string, m valueobject.Month) (monthcalc.Summary, error) {
	incomes, err := s.incomes.InMonth(ctx, userID, m)
	if err != nil {
		return monthcalc.Summary{}, fmt.Errorf("read incomes: %w", err)
	}
	fixedCosts, err := s.fixedCosts.InMonth(ctx, userID, m)
	if err != nil {
		return monthcalc.Summary{}, fmt.Errorf("read fixed costs: %w", err)
	}
	first, last := m.Days()
	expense, err := s.expenses.Total(ctx, userID, first, last)
	if err != nil {
		return monthcalc.Summary{}, fmt.Errorf("total expenses: %w", err)
	}
	return monthcalc.Calculate(m, incomes, monthcalc.Occurrences(m, fixedCosts), money.Satang(expense)), nil
}
