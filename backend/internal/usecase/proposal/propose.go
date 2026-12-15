package proposal

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/usecase/label"
)

// Why a change cannot be proposed. The model is told, and may try again.
var (
	ErrUnknownExpense       = errors.New("there is no expense with that id: take ids from list_expenses")
	ErrUnknownFixedCost     = errors.New("there is no fixed cost with that id: take ids from list_fixed_costs")
	ErrUnknownIncome        = errors.New("there is no income with that id: take ids from list_incomes")
	ErrUnknownCategory      = errors.New("there is no category of that name")
	ErrUnknownPaymentMethod = errors.New("there is no payment method of that name: take names from list_payment_methods")
	ErrNoOccurrence         = errors.New("that fixed cost has no occurrence in that month: take them from list_occurrences")
	ErrOccurrenceRecorded   = errors.New("that occurrence is already recorded as an expense")
	ErrNameTaken            = errors.New("that name is already in use")
	ErrNothingChanges       = errors.New("that changes nothing")
	ErrInvalidValue         = errors.New("name, amount or date is missing, or a value is not valid or too long")
)

// ExpenseChange says what an Expense is to hold. A nil field is left as it is, or takes its
// default on a new Expense. An empty Category or PaymentMethod means none.
type ExpenseChange struct {
	Name          *string
	Amount        *decimal.Decimal
	Date          *time.Time
	Category      *string
	PaymentMethod *string
	Paid          *bool
	Note          *string
}

// ProposeExpense proposes a new Expense, or with a targetID a change to one.
func (s *Service) ProposeExpense(ctx context.Context, userID, conversationID, targetID string, change ExpenseChange) (entity.Proposal, error) {
	proposed := entity.Proposal{ConversationID: conversationID, Entity: entity.ProposalExpense, Action: entity.ActionCreate}
	after := entity.ProposedValues{Date: s.today()}
	if targetID != "" {
		current, err := s.expenses.Get(ctx, userID, targetID)
		if isNotFound(err) {
			return entity.Proposal{}, ErrUnknownExpense
		}
		if err != nil {
			return entity.Proposal{}, err
		}
		before := valuesOf(current)
		proposed.Action, proposed.TargetID, proposed.Before = entity.ActionUpdate, targetID, &before
		after = before
	}
	if change.Name != nil {
		after.Name = strings.TrimSpace(*change.Name)
	}
	if change.Amount != nil {
		after.Amount = *change.Amount
	}
	if change.Date != nil {
		after.Date = *change.Date
	}
	if change.Paid != nil {
		after.Paid = *change.Paid
	}
	if change.Note != nil {
		after.Note = strings.TrimSpace(*change.Note)
	}
	if domain.TextRule(after.Name, entity.MaxExpenseNameLength) != "" || !after.Amount.IsPositive() ||
		after.Note != "" && domain.MultilineRule(after.Note, entity.MaxExpenseNoteLength) != "" {
		return entity.Proposal{}, ErrInvalidValue
	}

	if change.Category != nil {
		name := strings.TrimSpace(*change.Category)
		after.Category = nil
		if name != "" {
			found, ok, err := s.categories.FindByName(ctx, userID, name)
			switch {
			case err != nil:
				return entity.Proposal{}, err
			case ok:
				after.Category = &found
			case domain.TextRule(name, entity.MaxLabelNameLength) != "":
				return entity.Proposal{}, ErrInvalidValue
			default:
				proposed.NewCategory = name
			}
		}
	}
	if change.PaymentMethod != nil {
		name := strings.TrimSpace(*change.PaymentMethod)
		after.PaymentMethod = nil
		if name != "" {
			found, ok, err := s.paymentMethods.FindByName(ctx, userID, name)
			if err != nil {
				return entity.Proposal{}, err
			}
			if !ok {
				return entity.Proposal{}, ErrUnknownPaymentMethod
			}
			after.PaymentMethod = &found
		}
	}

	proposed.After = after
	if proposed.Before != nil && proposed.NewCategory == "" && changes(inputOf(*proposed.Before), inputOf(after)) == (changed{}) {
		return entity.Proposal{}, ErrNothingChanges
	}
	return s.store(ctx, userID, proposed)
}

// ProposeCategory proposes a new Category, or with a newName a new name for the one called name.
func (s *Service) ProposeCategory(ctx context.Context, userID, conversationID, name, newName string) (entity.Proposal, error) {
	return s.proposeLabel(ctx, userID, conversationID, entity.ProposalCategory, s.categories, ErrUnknownCategory, name, newName)
}

// ProposePaymentMethod is ProposeCategory for a Payment Method.
func (s *Service) ProposePaymentMethod(ctx context.Context, userID, conversationID, name, newName string) (entity.Proposal, error) {
	return s.proposeLabel(ctx, userID, conversationID, entity.ProposalPaymentMethod, s.paymentMethods,
		ErrUnknownPaymentMethod, name, newName)
}

func (s *Service) proposeLabel(ctx context.Context, userID, conversationID, kind string, labels *label.Service,
	unknown error, name, newName string,
) (entity.Proposal, error) {
	name, newName = strings.TrimSpace(name), strings.TrimSpace(newName)
	wanted := name
	if newName != "" {
		wanted = newName
	}
	if domain.TextRule(wanted, entity.MaxLabelNameLength) != "" {
		return entity.Proposal{}, ErrInvalidValue
	}
	proposed := entity.Proposal{
		ConversationID: conversationID, Entity: kind, Action: entity.ActionCreate,
		After: entity.ProposedValues{Name: wanted},
	}
	found, ok, err := labels.FindByName(ctx, userID, name)
	if err != nil {
		return entity.Proposal{}, err
	}
	if newName == "" {
		if ok {
			return entity.Proposal{}, ErrNameTaken
		}
		return s.store(ctx, userID, proposed)
	}
	if !ok {
		return entity.Proposal{}, unknown
	}
	if found.Name == newName {
		return entity.Proposal{}, ErrNothingChanges
	}
	other, taken, err := labels.FindByName(ctx, userID, newName)
	if err != nil {
		return entity.Proposal{}, err
	}
	if taken && other.ID != found.ID {
		return entity.Proposal{}, ErrNameTaken
	}
	proposed.Action, proposed.TargetID = entity.ActionUpdate, found.ID
	proposed.Before = &entity.ProposedValues{Name: found.Name}
	return s.store(ctx, userID, proposed)
}

func (s *Service) store(ctx context.Context, userID string, proposed entity.Proposal) (entity.Proposal, error) {
	proposed.CreatedAt = s.now().UTC()
	stored, err := s.proposals.Create(ctx, userID, proposed)
	if err != nil {
		return entity.Proposal{}, fmt.Errorf("store proposal: %w", err)
	}
	return stored, nil
}

// today is the current day in the app timezone, held as midnight UTC like every day.
func (s *Service) today() time.Time {
	year, month, day := s.now().In(s.clock.Location()).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func isNotFound(err error) bool {
	var failure *domain.Error
	return errors.As(err, &failure) && failure.Code == domain.CodeNotFound
}
