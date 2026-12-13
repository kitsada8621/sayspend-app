package chat

import (
	"context"

	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/usecase/label"
)

// The tools that list what the User set up.

func pageArgument(raw string) (int, error) {
	var args struct{ Page int }
	if err := arguments(raw, &args); err != nil {
		return 0, err
	}
	return max(args.Page, 1), nil
}

// listing is a page of items under key.
func listing(key string, items any, page, total int) map[string]any {
	return map[string]any{key: items, "page": page, "totalItems": total}
}

type listedIncome struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Amount string `json:"amount"`
	Active bool   `json:"active"`
}

func (s *Service) listIncomes(ctx context.Context, userID, raw string) (any, error) {
	page, err := pageArgument(raw)
	if err != nil {
		return nil, err
	}
	found, total, err := s.readers.Incomes.List(ctx, userID, nil, page, toolPageSize)
	if err != nil {
		return nil, err
	}
	listed := make([]listedIncome, len(found))
	for i, income := range found {
		listed[i] = listedIncome{ID: income.ID, Name: income.Name, Amount: income.Amount.StringFixed(2), Active: income.Active}
	}
	return listing("incomes", listed, page, total), nil
}

type listedFixedCost struct {
	ID                    string `json:"id"`
	Name                  string `json:"name"`
	Amount                string `json:"amount"`
	Active                bool   `json:"active"`
	InstallmentCount      *int   `json:"installmentCount,omitempty"`
	InstallmentsPaid      int    `json:"installmentsPaid"`
	InstallmentsRemaining *int   `json:"installmentsRemaining,omitempty"`
}

func (s *Service) listFixedCosts(ctx context.Context, userID, raw string) (any, error) {
	page, err := pageArgument(raw)
	if err != nil {
		return nil, err
	}
	found, total, err := s.readers.FixedCosts.List(ctx, userID, nil, page, toolPageSize)
	if err != nil {
		return nil, err
	}
	listed := make([]listedFixedCost, len(found))
	for i, f := range found {
		listed[i] = listedFixedCost{
			ID: f.ID, Name: f.Name, Amount: f.Amount.StringFixed(2), Active: f.Active, InstallmentCount: f.InstallmentCount,
			InstallmentsPaid: f.InstallmentsPaid, InstallmentsRemaining: f.InstallmentsRemaining,
		}
	}
	return listing("fixedCosts", listed, page, total), nil
}

type listedOccurrence struct {
	FixedCostID string `json:"fixedCostId"`
	Name        string `json:"name"`
	// Amount is what counts: the actual one, or else the estimate.
	Amount                string `json:"amount"`
	EstimatedAmount       string `json:"estimatedAmount"`
	ActualAmount          string `json:"actualAmount,omitempty"`
	Paid                  bool   `json:"paid"`
	InstallmentNumber     *int   `json:"installmentNumber,omitempty"`
	InstallmentCount      *int   `json:"installmentCount,omitempty"`
	InstallmentsRemaining *int   `json:"installmentsRemaining,omitempty"`
}

func (s *Service) listOccurrences(ctx context.Context, userID, raw string) (any, error) {
	var args struct {
		Month string
		Page  int
	}
	if err := arguments(raw, &args); err != nil {
		return nil, err
	}
	wanted, err := s.monthOrCurrent(args.Month)
	if err != nil {
		return nil, err
	}
	page := max(args.Page, 1)
	found, total, err := s.readers.FixedCosts.Occurrences(ctx, userID, wanted, page, toolPageSize)
	if err != nil {
		return nil, err
	}
	listed := make([]listedOccurrence, len(found))
	for i, o := range found {
		listed[i] = listedOccurrence{
			FixedCostID:       o.FixedCostID,
			Name:              o.Name,
			Amount:            money.FromSatang(o.Effective()).StringFixed(2),
			EstimatedAmount:   money.FromSatang(o.Estimated).StringFixed(2),
			Paid:              o.Paid,
			InstallmentNumber: o.InstallmentNumber, InstallmentCount: o.InstallmentCount,
			InstallmentsRemaining: o.InstallmentsRemaining,
		}
		if o.Actual != nil {
			listed[i].ActualAmount = money.FromSatang(o.Actual).StringFixed(2)
		}
	}
	result := listing("occurrences", listed, page, total)
	result["month"] = wanted.String()
	return result, nil
}

// listLabels lists the names of one kind of label, under key.
func listLabels(ctx context.Context, labels *label.Service, key, userID, raw string) (any, error) {
	page, err := pageArgument(raw)
	if err != nil {
		return nil, err
	}
	found, total, err := labels.List(ctx, userID, page, toolPageSize)
	if err != nil {
		return nil, err
	}
	names := make([]string, len(found))
	for i, one := range found {
		names[i] = one.Name
	}
	return listing(key, names, page, total), nil
}
