package fixedcost

import (
	"context"
	"fmt"

	"github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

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

// Occurrence returns the Occurrence of the Fixed Cost fixedCostID in m, and false when it has none.
func (s *Service) Occurrence(ctx context.Context, userID string, m valueobject.Month, fixedCostID string) (monthcalc.Occurrence, bool, error) {
	fixedCosts, err := s.fixedCosts.InMonth(ctx, userID, m)
	if err != nil {
		return monthcalc.Occurrence{}, false, fmt.Errorf("read fixed costs: %w", err)
	}
	for _, o := range monthcalc.Occurrences(m, fixedCosts) {
		if o.FixedCostID == fixedCostID {
			return o, true, nil
		}
	}
	return monthcalc.Occurrence{}, false, nil
}
