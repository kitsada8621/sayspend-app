package fixedcost

import (
	"context"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// OccurrenceChanges is what to record for an Occurrence. Nil leaves Paid as it is.
type OccurrenceChanges struct {
	// SetActualAmount replaces the actual amount with ActualAmount, where nil means the estimate.
	SetActualAmount bool
	ActualAmount    *decimal.Decimal
	Paid            *bool
}

// Occurrences returns one page of the Occurrences of m and how many there are.
func (s *Service) Occurrences(ctx context.Context, userID string, m valueobject.Month, page, pageSize int) ([]monthcalc.Occurrence, int, error) {
	fixedCosts, err := s.fixedCosts.InMonth(ctx, userID, m)
	if err != nil {
		return nil, 0, fmt.Errorf("read fixed costs: %w", err)
	}
	// Paged after the installment rule, which lives in the domain only.
	all := monthcalc.Occurrences(m, fixedCosts)
	from := min((page-1)*pageSize, len(all))
	return all[from:min(from+pageSize, len(all))], len(all), nil
}

// Occurrence returns the Occurrence of one Fixed Cost in m, and false when it has none.
func (s *Service) Occurrence(ctx context.Context, userID, id string, m valueobject.Month) (monthcalc.Occurrence, bool, error) {
	fixedCosts, err := s.fixedCosts.InMonth(ctx, userID, m)
	if err != nil {
		return monthcalc.Occurrence{}, false, fmt.Errorf("read fixed costs: %w", err)
	}
	for _, o := range monthcalc.Occurrences(m, fixedCosts) {
		if strings.EqualFold(o.FixedCostID, id) {
			return o, true, nil
		}
	}
	return monthcalc.Occurrence{}, false, nil
}

// SetOccurrence records the actual amount or Paid Status of the Occurrence of m.
func (s *Service) SetOccurrence(ctx context.Context, userID, id string, m valueobject.Month, changes OccurrenceChanges) (monthcalc.Occurrence, error) {
	changed, found, err := s.fixedCosts.ChangeOccurrence(ctx, userID, id, m, func(f *monthcalc.FixedCost) error {
		if len(monthcalc.Occurrences(m, []monthcalc.FixedCost{*f})) == 0 {
			return &domain.Error{Code: domain.CodeBusinessRule, Reason: "no_occurrence"}
		}
		if changes.SetActualAmount {
			f.Actual = nil
			if changes.ActualAmount != nil {
				f.Actual = money.Satang(*changes.ActualAmount)
			}
		}
		if changes.Paid != nil {
			f.Paid = *changes.Paid
		}
		return nil
	})
	if err != nil {
		return monthcalc.Occurrence{}, fmt.Errorf("change occurrence: %w", err)
	}
	if !found {
		return monthcalc.Occurrence{}, notFound()
	}
	// The record of m changes neither its periods nor what was paid before it, so it is there.
	return monthcalc.Occurrences(m, []monthcalc.FixedCost{changed})[0], nil
}
