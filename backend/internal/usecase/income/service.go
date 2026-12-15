// Package income lets a User manage their Incomes.
package income

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// Service manages Incomes. userID is always the authenticated User.
type Service struct {
	incomes Repository
	clock   valueobject.Clock
}

// NewService wires the use case.
func NewService(incomes Repository, clock valueobject.Clock) *Service {
	return &Service{incomes: incomes, clock: clock}
}

// Income is an Income as it stands in the current Month.
type Income struct {
	ID     string
	Name   string
	Amount decimal.Decimal
	Active bool
}

// Changes is what to replace in an Income. Nil leaves a field as it is.
type Changes struct {
	Name   *string
	Amount *decimal.Decimal
}

// List returns one page of the User's Incomes and how many there are.
func (s *Service) List(ctx context.Context, userID string, active *bool, page, pageSize int) ([]Income, int, error) {
	current := s.clock.CurrentMonth()
	found, total, err := s.incomes.List(ctx, userID, current, active, (page-1)*pageSize, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("list incomes: %w", err)
	}
	incomes := make([]Income, len(found))
	for i, one := range found {
		incomes[i] = at(one, current)
	}
	return incomes, total, nil
}

// Get returns one Income of the User.
func (s *Service) Get(ctx context.Context, userID, id string) (Income, error) {
	found, ok, err := s.incomes.Find(ctx, userID, id)
	if err != nil {
		return Income{}, fmt.Errorf("find income: %w", err)
	}
	if !ok {
		return Income{}, notFound()
	}
	return at(found, s.clock.CurrentMonth()), nil
}

// Create adds an Income that is Active from the current Month.
func (s *Service) Create(ctx context.Context, userID, name string, amount decimal.Decimal) (Income, error) {
	current := s.clock.CurrentMonth()
	created := entity.Income{Name: name}
	created.Schedule.SetAmount(current, money.Satang(amount))
	created.Schedule.TurnOn(current)
	id, err := s.incomes.Create(ctx, userID, created)
	if err != nil {
		return Income{}, fmt.Errorf("create income: %w", err)
	}
	created.ID = id
	return at(created, current), nil
}

// Update changes the name, or the amount from the current Month on.
func (s *Service) Update(ctx context.Context, userID, id string, changes Changes) (Income, error) {
	current := s.clock.CurrentMonth()
	return s.change(ctx, userID, id, current, func(i *entity.Income) {
		if changes.Name != nil {
			i.Name = *changes.Name
		}
		if changes.Amount != nil {
			i.Schedule.SetAmount(current, money.Satang(*changes.Amount))
		}
	})
}

// SetActive turns an Income on or off from the current Month.
func (s *Service) SetActive(ctx context.Context, userID, id string, active bool) (Income, error) {
	current := s.clock.CurrentMonth()
	return s.change(ctx, userID, id, current, func(i *entity.Income) {
		if active {
			i.Schedule.TurnOn(current)
		} else {
			i.Schedule.TurnOff(current)
		}
	})
}

// Delete turns an Income off and hides it.
func (s *Service) Delete(ctx context.Context, userID, id string) error {
	current := s.clock.CurrentMonth()
	_, err := s.change(ctx, userID, id, current, func(i *entity.Income) {
		i.Schedule.TurnOff(current)
		i.Deleted = true
	})
	return err
}

func (s *Service) change(ctx context.Context, userID, id string, current valueobject.Month, change func(*entity.Income)) (Income, error) {
	changed, found, err := s.incomes.Change(ctx, userID, id, change)
	if err != nil {
		return Income{}, fmt.Errorf("change income: %w", err)
	}
	if !found {
		return Income{}, notFound()
	}
	return at(changed, current), nil
}

func at(i entity.Income, m valueobject.Month) Income {
	return Income{ID: i.ID, Name: i.Name, Amount: money.FromSatang(i.Schedule.AmountAt(m)), Active: i.Schedule.ActiveIn(m)}
}

// Another User's Income looks the same as none.
func notFound() error { return &domain.Error{Code: domain.CodeNotFound} }
