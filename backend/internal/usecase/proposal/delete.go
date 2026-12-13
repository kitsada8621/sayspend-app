package proposal

import (
	"context"
	"fmt"
	"strings"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
	"github.com/kitsada8621/sayspend-app/internal/usecase/expense"
	"github.com/kitsada8621/sayspend-app/internal/usecase/fixedcost"
	"github.com/kitsada8621/sayspend-app/internal/usecase/income"
	"github.com/kitsada8621/sayspend-app/internal/usecase/label"
)

// MaxDeleteTargets is how many records one card deletes at most. They are read and deleted one
// by one through the services of their entity, so this also bounds the queries of a request.
const MaxDeleteTargets = 20

// ErrDeleteCount is told to the model, which may try again.
var ErrDeleteCount = fmt.Errorf("give 1 to %d records to delete", MaxDeleteTargets)

// ProposeDelete proposes to delete records of one kind: Expenses, Fixed Costs and Incomes by
// id, Categories and Payment Methods by name.
func (s *Service) ProposeDelete(ctx context.Context, userID, conversationID, kind string, keys []string) (entity.Proposal, error) {
	return s.proposeDelete(ctx, userID, conversationID, kind, keys, func(key string) (entity.DeleteTarget, error) {
		switch kind {
		case entity.ProposalExpense:
			found, err := s.expenses.Get(ctx, userID, key)
			return entity.DeleteTarget{ID: found.ID, Values: valuesOf(found)}, unknownWhenNotFound(err, ErrUnknownExpense)
		case entity.ProposalFixedCost:
			found, err := s.fixedCosts.Get(ctx, userID, key)
			return entity.DeleteTarget{ID: found.ID, Values: fixedCostValues(found)}, unknownWhenNotFound(err, ErrUnknownFixedCost)
		case entity.ProposalIncome:
			found, err := s.incomes.Get(ctx, userID, key)
			return entity.DeleteTarget{ID: found.ID, Values: incomeValues(found)}, unknownWhenNotFound(err, ErrUnknownIncome)
		case entity.ProposalCategory:
			return labelTarget(ctx, userID, s.categories, key, ErrUnknownCategory)
		case entity.ProposalPaymentMethod:
			return labelTarget(ctx, userID, s.paymentMethods, key, ErrUnknownPaymentMethod)
		}
		return entity.DeleteTarget{}, fmt.Errorf("cannot delete entity %q", kind)
	})
}

// ProposeClearOccurrences proposes to delete what is recorded for the Occurrences of Fixed
// Costs in a Month, the current one when month is nil.
func (s *Service) ProposeClearOccurrences(ctx context.Context, userID, conversationID string,
	month *valueobject.Month, fixedCostIDs []string,
) (entity.Proposal, error) {
	wanted := s.clock.CurrentMonth()
	if month != nil {
		wanted = *month
	}
	return s.proposeDelete(ctx, userID, conversationID, entity.ProposalOccurrence, fixedCostIDs,
		func(id string) (entity.DeleteTarget, error) {
			current, found, err := s.fixedCosts.Occurrence(ctx, userID, id, wanted)
			switch {
			case err != nil:
				return entity.DeleteTarget{}, err
			case !found:
				return entity.DeleteTarget{}, ErrNoOccurrence
			case current.Actual == nil && !current.Paid:
				return entity.DeleteTarget{}, ErrNothingChanges
			}
			return entity.DeleteTarget{ID: current.FixedCostID, Values: occurrenceValues(current)}, nil
		})
}

// proposeDelete stores a card that lists what find reads for each key, each record once.
func (s *Service) proposeDelete(ctx context.Context, userID, conversationID, kind string, keys []string,
	find func(string) (entity.DeleteTarget, error),
) (entity.Proposal, error) {
	if len(keys) == 0 || len(keys) > MaxDeleteTargets {
		return entity.Proposal{}, ErrDeleteCount
	}
	proposed := entity.Proposal{ConversationID: conversationID, Entity: kind, Action: entity.ActionDelete}
	listed := make(map[string]bool, len(keys))
	for _, key := range keys {
		target, err := find(strings.TrimSpace(key))
		if err != nil {
			return entity.Proposal{}, err
		}
		if !listed[target.ID] {
			listed[target.ID] = true
			proposed.Deletes = append(proposed.Deletes, target)
		}
	}
	return s.store(ctx, userID, proposed)
}

func labelTarget(ctx context.Context, userID string, labels *label.Service, name string, unknown error) (entity.DeleteTarget, error) {
	found, ok, err := labels.FindByName(ctx, userID, name)
	if err == nil && !ok {
		err = unknown
	}
	return entity.DeleteTarget{ID: found.ID, Values: entity.ProposedValues{Name: found.Name}}, err
}

func unknownWhenNotFound(err, unknown error) error {
	if isNotFound(err) {
		return unknown
	}
	return err
}

// applyDelete deletes what a Proposal lists, by the delete rule of its entity. When one of
// them is gone the Proposal is stale, and the transaction keeps the others.
func (s *Service) applyDelete(ctx context.Context, userID string, p entity.Proposal, records Records) error {
	var remove func(entity.DeleteTarget) error
	switch p.Entity {
	case entity.ProposalExpense:
		expenses := expense.NewService(records.Expenses, s.clock)
		remove = func(t entity.DeleteTarget) error { return expenses.Delete(ctx, userID, t.ID) }
	case entity.ProposalCategory:
		categories := label.NewService(records.Categories)
		remove = func(t entity.DeleteTarget) error { return categories.Delete(ctx, userID, t.ID) }
	case entity.ProposalPaymentMethod:
		methods := label.NewService(records.PaymentMethods)
		remove = func(t entity.DeleteTarget) error { return methods.Delete(ctx, userID, t.ID) }
	case entity.ProposalFixedCost:
		fixedCosts := fixedcost.NewService(records.FixedCosts, s.clock)
		remove = func(t entity.DeleteTarget) error { return fixedCosts.Delete(ctx, userID, t.ID) }
	case entity.ProposalIncome:
		incomes := income.NewService(records.Incomes, s.clock)
		remove = func(t entity.DeleteTarget) error { return incomes.Delete(ctx, userID, t.ID) }
	case entity.ProposalOccurrence:
		// Without an actual amount and unpaid is the same as nothing recorded.
		fixedCosts := fixedcost.NewService(records.FixedCosts, s.clock)
		remove = func(t entity.DeleteTarget) error {
			// Clearing must not wipe a record other than the one the card shows.
			current, found, err := fixedCosts.Occurrence(ctx, userID, t.ID, t.Values.Month)
			if err != nil {
				return err
			}
			if !found || !sameRecord(occurrenceValues(current), t.Values) {
				return stale()
			}
			unpaid := false
			_, err = fixedCosts.SetOccurrence(ctx, userID, t.ID, t.Values.Month,
				fixedcost.OccurrenceChanges{SetActualAmount: true, Paid: &unpaid})
			return err
		}
	default:
		return fmt.Errorf("unknown entity %q of proposal %s", p.Entity, p.ID)
	}
	for _, target := range p.Deletes {
		err := remove(target)
		if isNotFound(err) {
			return stale()
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// sameRecord says whether two readings of an Occurrence have the same record.
func sameRecord(a, b entity.ProposedValues) bool {
	return a.Paid == b.Paid && sameAmount(a.ActualAmount, b.ActualAmount)
}
