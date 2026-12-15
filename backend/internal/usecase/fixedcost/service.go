// Package fixedcost lets a User manage their Fixed Costs.
package fixedcost

import (
	"context"
	"errors"
	"fmt"

	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// Service manages Fixed Costs. userID is always the authenticated User.
type Service struct {
	fixedCosts Repository
	clock      valueobject.Clock
}

// NewService wires the use case.
func NewService(fixedCosts Repository, clock valueobject.Clock) *Service {
	return &Service{fixedCosts: fixedCosts, clock: clock}
}

// FixedCost is a Fixed Cost as it stands in the current Month.
type FixedCost struct {
	ID     string
	Name   string
	Amount decimal.Decimal
	// Active is whether it is switched on. One turned off this Month still counts in it.
	Active           bool
	InstallmentCount *int
	InstallmentsPaid int
	// InstallmentsRemaining is nil while there is no end.
	InstallmentsRemaining *int
	CreatedMonth          valueobject.Month
	// Category and PaymentMethod are nil for none.
	Category      *entity.Label
	PaymentMethod *entity.Label
}

// Input is what creates a Fixed Cost. A nil InstallmentCount means no end.
type Input struct {
	Name             string
	Amount           decimal.Decimal
	InstallmentCount *int
	// CategoryID and PaymentMethodID are empty for none.
	CategoryID      string
	PaymentMethodID string
}

// Changes is what to replace in a Fixed Cost. Nil leaves a field as it is.
type Changes struct {
	Name   *string
	Amount *decimal.Decimal
	// SetInstallmentCount replaces the count with InstallmentCount, where nil means no end.
	SetInstallmentCount bool
	InstallmentCount    *int
	// SetCategory replaces the Category with CategoryID, where empty means none. The Payment
	// Method works the same way.
	SetCategory      bool
	CategoryID       string
	SetPaymentMethod bool
	PaymentMethodID  string
}

// List returns one page of the User's Fixed Costs and how many there are.
func (s *Service) List(ctx context.Context, userID string, active *bool, page, pageSize int) ([]FixedCost, int, error) {
	current := s.clock.CurrentMonth()
	found, total, err := s.fixedCosts.List(ctx, userID, active, (page-1)*pageSize, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("list fixed costs: %w", err)
	}
	fixedCosts := make([]FixedCost, len(found))
	for i, one := range found {
		fixedCosts[i] = at(one, current)
	}
	return fixedCosts, total, nil
}

// Get returns one Fixed Cost of the User.
func (s *Service) Get(ctx context.Context, userID, id string) (FixedCost, error) {
	found, ok, err := s.fixedCosts.Find(ctx, userID, id)
	if err != nil {
		return FixedCost{}, fmt.Errorf("find fixed cost: %w", err)
	}
	if !ok {
		return FixedCost{}, notFound()
	}
	return at(found, s.clock.CurrentMonth()), nil
}

// Create adds a Fixed Cost that is Active from the current Month.
func (s *Service) Create(ctx context.Context, userID string, input Input) (FixedCost, error) {
	current := s.clock.CurrentMonth()
	created := entity.FixedCost{
		Name:             input.Name,
		InstallmentCount: input.InstallmentCount,
		Category:         labelOf(input.CategoryID),
		PaymentMethod:    labelOf(input.PaymentMethodID),
	}
	created.Schedule.SetAmount(current, money.Satang(input.Amount))
	created.Schedule.TurnOn(current)
	id, err := s.fixedCosts.Create(ctx, userID, created)
	if err != nil {
		return FixedCost{}, writeError("create fixed cost", err)
	}
	// Read back, for the names of the labels.
	return s.Get(ctx, userID, id)
}

// Update changes the name, the Installment Count, or the amount from the current Month on.
func (s *Service) Update(ctx context.Context, userID, id string, changes Changes) (FixedCost, error) {
	current := s.clock.CurrentMonth()
	updated, err := s.change(ctx, userID, id, current, func(f *entity.FixedCost) {
		if changes.Name != nil {
			f.Name = *changes.Name
		}
		if changes.Amount != nil {
			f.Schedule.SetAmount(current, money.Satang(*changes.Amount))
		}
		if changes.SetInstallmentCount {
			f.InstallmentCount = changes.InstallmentCount
		}
		if changes.SetCategory {
			f.Category = labelOf(changes.CategoryID)
		}
		if changes.SetPaymentMethod {
			f.PaymentMethod = labelOf(changes.PaymentMethodID)
		}
	})
	if err != nil {
		return FixedCost{}, err
	}
	if !changes.SetCategory && !changes.SetPaymentMethod {
		return updated, nil
	}
	// Read back, for the names of the labels.
	return s.Get(ctx, userID, id)
}

// SetActive turns a Fixed Cost on from the current Month, or off after it.
func (s *Service) SetActive(ctx context.Context, userID, id string, active bool) (FixedCost, error) {
	current := s.clock.CurrentMonth()
	return s.change(ctx, userID, id, current, func(f *entity.FixedCost) {
		if active {
			f.Schedule.TurnOn(current)
		} else {
			f.Schedule.TurnOffAfter(current)
		}
	})
}

// Delete turns a Fixed Cost off and hides it.
func (s *Service) Delete(ctx context.Context, userID, id string) error {
	current := s.clock.CurrentMonth()
	_, err := s.change(ctx, userID, id, current, func(f *entity.FixedCost) {
		f.Schedule.TurnOffAfter(current)
		f.Deleted = true
	})
	return err
}

func (s *Service) change(ctx context.Context, userID, id string, current valueobject.Month, change func(*entity.FixedCost)) (FixedCost, error) {
	changed, found, err := s.fixedCosts.Change(ctx, userID, id, change)
	if err != nil {
		return FixedCost{}, writeError("change fixed cost", err)
	}
	if !found {
		return FixedCost{}, notFound()
	}
	return at(changed, current), nil
}

func at(f entity.FixedCost, m valueobject.Month) FixedCost {
	paid, remaining := monthcalc.Installments(f.InstallmentCount, f.PaidMonths)
	return FixedCost{
		ID:                    f.ID,
		Name:                  f.Name,
		Amount:                money.FromSatang(f.Schedule.AmountAt(m)),
		Active:                f.Schedule.IsOn(),
		InstallmentCount:      f.InstallmentCount,
		InstallmentsPaid:      paid,
		InstallmentsRemaining: remaining,
		// A Fixed Cost always keeps the period it was created with.
		CreatedMonth:  f.Schedule.Periods[0].From,
		Category:      f.Category,
		PaymentMethod: f.PaymentMethod,
	}
}

// labelOf names a label by its id alone, or none for an empty id. The store fills in the name.
func labelOf(id string) *entity.Label {
	if id == "" {
		return nil
	}
	return &entity.Label{ID: id}
}

func writeError(action string, err error) error {
	switch {
	case errors.Is(err, domain.ErrUnknownCategory):
		return &domain.Error{Code: domain.CodeBusinessRule, Reason: "unknown_category"}
	case errors.Is(err, domain.ErrUnknownPaymentMethod):
		return &domain.Error{Code: domain.CodeBusinessRule, Reason: "unknown_payment_method"}
	}
	return fmt.Errorf("%s: %w", action, err)
}

// Another User's Fixed Cost looks the same as none.
func notFound() error { return &domain.Error{Code: domain.CodeNotFound} }
