// Package month totals the Months of a User.
package month

import (
	"context"
	"fmt"
	"math/big"
	"slices"
	"time"

	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// How many Months the bars of the Dashboard cover.
const dashboardMonths = 6

// Incomes reads the Incomes of a User.
type Incomes interface {
	// InMonths returns what is Active in each of months, deleted Incomes included.
	InMonths(ctx context.Context, userID string, months []valueobject.Month) (map[valueobject.Month][]*monthcalc.Recurring, error)
}

// FixedCosts reads the Fixed Costs of a User.
type FixedCosts interface {
	// InMonths returns what is Active in each of months, deleted Fixed Costs included.
	InMonths(ctx context.Context, userID string, months []valueobject.Month) (map[valueobject.Month][]monthcalc.FixedCost, error)
}

// Spent is what the Expenses of one Category dated in one Month add up to.
type Spent struct {
	Month valueobject.Month
	// CategoryID and CategoryName are empty for the Expenses without a Category.
	CategoryID   string
	CategoryName string
	Amount       decimal.Decimal
}

// Expenses reads the Expenses of a User.
type Expenses interface {
	// ByCategory adds up the Expenses dated from the first day to the last, per Month and
	// Category. Categories come by name, the Expenses without one last.
	ByCategory(ctx context.Context, userID string, from, to time.Time) ([]Spent, error)
}

// Spending is what the Expenses of a range of days add up to, per Category and in all.
type Spending struct {
	// Categories come largest first. Their Month is not set.
	Categories []Spent
	Total      decimal.Decimal
}

// Totals is the totals of one of several Months.
type Totals struct {
	Month   valueobject.Month
	Summary monthcalc.Summary
}

// Dashboard is the totals of a Month, how its spending splits, and the Months that lead up to it.
type Dashboard struct {
	Month   valueobject.Month
	Summary monthcalc.Summary
	Pie     []monthcalc.Slice
	// Bars are oldest first and end at Month.
	Bars []Totals
}

// Service totals Months. userID is always the authenticated User.
type Service struct {
	incomes    Incomes
	fixedCosts FixedCosts
	expenses   Expenses
	clock      valueobject.Clock
}

// NewService wires the use case.
func NewService(incomes Incomes, fixedCosts FixedCosts, expenses Expenses, clock valueobject.Clock) *Service {
	return &Service{incomes: incomes, fixedCosts: fixedCosts, expenses: expenses, clock: clock}
}

// Summary computes the totals of m. Nothing of it is stored.
func (s *Service) Summary(ctx context.Context, userID string, m valueobject.Month) (monthcalc.Summary, error) {
	totals, _, err := s.totals(ctx, userID, []valueobject.Month{m})
	if err != nil {
		return monthcalc.Summary{}, err
	}
	return totals[0].Summary, nil
}

// SpendingByCategory adds up the Expenses dated from the first day to the last per Category.
func (s *Service) SpendingByCategory(ctx context.Context, userID string, from, to time.Time) (Spending, error) {
	spent, err := s.expenses.ByCategory(ctx, userID, from, to)
	if err != nil {
		return Spending{}, fmt.Errorf("total expenses: %w", err)
	}
	// The rows of several Months are merged into one per Category.
	indexOf := make(map[string]int, len(spent))
	var spending Spending
	for _, row := range spent {
		i, seen := indexOf[row.CategoryID]
		if !seen {
			i = len(spending.Categories)
			indexOf[row.CategoryID] = i
			spending.Categories = append(spending.Categories, Spent{CategoryID: row.CategoryID, CategoryName: row.CategoryName})
		}
		spending.Categories[i].Amount = spending.Categories[i].Amount.Add(row.Amount)
		spending.Total = spending.Total.Add(row.Amount)
	}
	slices.SortStableFunc(spending.Categories, func(a, b Spent) int { return b.Amount.Cmp(a.Amount) })
	return spending, nil
}

// Dashboard computes the Dashboard of m, or of the current Month when m is nil.
func (s *Service) Dashboard(ctx context.Context, userID string, m *valueobject.Month) (Dashboard, error) {
	selected := s.clock.CurrentMonth()
	if m != nil {
		selected = *m
	}
	months := make([]valueobject.Month, dashboardMonths)
	for i, month := dashboardMonths-1, selected; i >= 0; i, month = i-1, month.Previous() {
		months[i] = month
	}
	bars, categories, err := s.totals(ctx, userID, months)
	if err != nil {
		return Dashboard{}, err
	}
	summary := bars[dashboardMonths-1].Summary
	return Dashboard{
		Month:   selected,
		Summary: summary,
		Pie:     monthcalc.Pie(categories[selected], summary.FixedCost),
		Bars:    bars,
	}, nil
}

// totals computes each of months, which are in order, and what its Expenses add up to per
// Category. It reads once per source however many Months there are.
func (s *Service) totals(ctx context.Context, userID string, months []valueobject.Month) ([]Totals, map[valueobject.Month][]monthcalc.CategoryTotal, error) {
	incomes, err := s.incomes.InMonths(ctx, userID, months)
	if err != nil {
		return nil, nil, fmt.Errorf("read incomes: %w", err)
	}
	fixedCosts, err := s.fixedCosts.InMonths(ctx, userID, months)
	if err != nil {
		return nil, nil, fmt.Errorf("read fixed costs: %w", err)
	}
	from, _ := months[0].Days()
	_, to := months[len(months)-1].Days()
	spent, err := s.expenses.ByCategory(ctx, userID, from, to)
	if err != nil {
		return nil, nil, fmt.Errorf("total expenses: %w", err)
	}

	categories := make(map[valueobject.Month][]monthcalc.CategoryTotal, len(months))
	expense := make(map[valueobject.Month]*big.Int, len(months))
	for _, m := range months {
		expense[m] = new(big.Int)
	}
	for _, row := range spent {
		satang := money.Satang(row.Amount)
		categories[row.Month] = append(categories[row.Month],
			monthcalc.CategoryTotal{ID: row.CategoryID, Name: row.CategoryName, Satang: satang})
		expense[row.Month].Add(expense[row.Month], satang)
	}

	bars := make([]Totals, len(months))
	for i, m := range months {
		bars[i] = Totals{Month: m, Summary: monthcalc.Calculate(m, incomes[m], monthcalc.Occurrences(m, fixedCosts[m]), expense[m])}
	}
	return bars, categories, nil
}
