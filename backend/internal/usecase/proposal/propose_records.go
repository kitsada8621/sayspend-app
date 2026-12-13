package proposal

import (
	"context"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// RecurringChange says what an Income or a Fixed Cost is to hold. A nil field is left as it
// is. An InstallmentCount, which only a Fixed Cost has, of 0 means no end.
type RecurringChange struct {
	Name             *string
	Amount           *decimal.Decimal
	InstallmentCount *int
}

// OccurrenceChange says what to record for an Occurrence. A nil field is left as it is.
type OccurrenceChange struct {
	// SetActualAmount replaces the actual amount with ActualAmount, where nil means the estimate.
	SetActualAmount bool
	ActualAmount    *decimal.Decimal
	Paid            *bool
}

// ProposeFixedCost proposes a new Fixed Cost, or with a targetID a change to one.
func (s *Service) ProposeFixedCost(ctx context.Context, userID, conversationID, targetID string, change RecurringChange) (entity.Proposal, error) {
	proposed := entity.Proposal{ConversationID: conversationID, Entity: entity.ProposalFixedCost, Action: entity.ActionCreate}
	var after entity.ProposedValues
	if targetID != "" {
		current, err := s.fixedCosts.Get(ctx, userID, targetID)
		if isNotFound(err) {
			return entity.Proposal{}, ErrUnknownFixedCost
		}
		if err != nil {
			return entity.Proposal{}, err
		}
		before := fixedCostValues(current)
		proposed.Action, proposed.TargetID, proposed.Before = entity.ActionUpdate, current.ID, &before
		after = before
	}
	change.applyTo(&after)
	if count := change.InstallmentCount; count != nil {
		if *count < 0 || *count > entity.MaxInstallmentCount {
			return entity.Proposal{}, ErrInvalidValue
		}
		after.InstallmentCount = count
		if *count == 0 {
			after.InstallmentCount = nil
		}
	}
	return s.storeRecurring(ctx, userID, proposed, after, entity.MaxFixedCostNameLength)
}

// ProposeIncome proposes a new Income, or with a targetID a change to one.
func (s *Service) ProposeIncome(ctx context.Context, userID, conversationID, targetID string, change RecurringChange) (entity.Proposal, error) {
	proposed := entity.Proposal{ConversationID: conversationID, Entity: entity.ProposalIncome, Action: entity.ActionCreate}
	var after entity.ProposedValues
	if targetID != "" {
		current, err := s.incomes.Get(ctx, userID, targetID)
		if isNotFound(err) {
			return entity.Proposal{}, ErrUnknownIncome
		}
		if err != nil {
			return entity.Proposal{}, err
		}
		before := incomeValues(current)
		proposed.Action, proposed.TargetID, proposed.Before = entity.ActionUpdate, current.ID, &before
		after = before
	}
	change.applyTo(&after)
	return s.storeRecurring(ctx, userID, proposed, after, entity.MaxIncomeNameLength)
}

// applyTo sets the name and amount that change.
func (c RecurringChange) applyTo(values *entity.ProposedValues) {
	if c.Name != nil {
		values.Name = strings.TrimSpace(*c.Name)
	}
	if c.Amount != nil {
		values.Amount = *c.Amount
	}
}

func (s *Service) storeRecurring(ctx context.Context, userID string, proposed entity.Proposal,
	after entity.ProposedValues, maxNameLength int,
) (entity.Proposal, error) {
	if domain.TextRule(after.Name, maxNameLength) != "" || !after.Amount.IsPositive() {
		return entity.Proposal{}, ErrInvalidValue
	}
	if b := proposed.Before; b != nil && b.Name == after.Name && b.Amount.Equal(after.Amount) &&
		sameCount(b.InstallmentCount, after.InstallmentCount) {
		return entity.Proposal{}, ErrNothingChanges
	}
	proposed.After = after
	return s.store(ctx, userID, proposed)
}

// ProposeOccurrence proposes what to record for the Occurrence of a Fixed Cost in a Month,
// the current one when month is nil.
func (s *Service) ProposeOccurrence(ctx context.Context, userID, conversationID, fixedCostID string,
	month *valueobject.Month, change OccurrenceChange,
) (entity.Proposal, error) {
	wanted := s.clock.CurrentMonth()
	if month != nil {
		wanted = *month
	}
	current, found, err := s.fixedCosts.Occurrence(ctx, userID, fixedCostID, wanted)
	if err != nil {
		return entity.Proposal{}, err
	}
	if !found {
		return entity.Proposal{}, ErrNoOccurrence
	}
	before := occurrenceValues(current)
	after := before
	if change.SetActualAmount {
		after.ActualAmount = change.ActualAmount
	}
	if change.Paid != nil {
		after.Paid = *change.Paid
	}
	if sameAmount(before.ActualAmount, after.ActualAmount) && before.Paid == after.Paid {
		return entity.Proposal{}, ErrNothingChanges
	}
	return s.store(ctx, userID, entity.Proposal{
		ConversationID: conversationID, Entity: entity.ProposalOccurrence, Action: entity.ActionUpdate,
		TargetID: current.FixedCostID, Before: &before, After: after,
	})
}
