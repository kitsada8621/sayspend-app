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
