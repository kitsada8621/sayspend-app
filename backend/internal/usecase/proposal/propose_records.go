package proposal

import (
	"context"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// RecurringChange says what an Income or a Fixed Cost is to hold. A nil field is left as it
// is. An InstallmentCount, which only a Fixed Cost has, of 0 means no end.
type RecurringChange struct {
	Name             *string
	Amount           *decimal.Decimal
	InstallmentCount *int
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
