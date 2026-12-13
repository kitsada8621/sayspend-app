package chat

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
	"github.com/kitsada8621/sayspend-app/internal/usecase/proposal"
)

// The tools that propose a change. They write a Proposal and nothing else.
const (
	toolCreateExpense  = "propose_create_expense"
	toolUpdateExpense  = "propose_update_expense"
	toolCreateCategory = "propose_create_category"
	toolUpdateCategory = "propose_update_category"

	toolCreatePaymentMethod = "propose_create_payment_method"
	toolUpdatePaymentMethod = "propose_update_payment_method"
	toolCreateFixedCost     = "propose_create_fixed_cost"
	toolUpdateFixedCost     = "propose_update_fixed_cost"
	toolCreateIncome        = "propose_create_income"
	toolUpdateIncome        = "propose_update_income"
	toolUpdateOccurrence    = "propose_update_occurrence"

	toolDeleteExpense       = "propose_delete_expense"
	toolDeleteCategory      = "propose_delete_category"
	toolDeletePaymentMethod = "propose_delete_payment_method"
	toolDeleteFixedCost     = "propose_delete_fixed_cost"
	toolDeleteIncome        = "propose_delete_income"
	toolDeleteOccurrence    = "propose_delete_occurrence"
)

// The database refuses anything else as an id.
var uuidShape = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// expenseFields is the schema of what an Expense holds, added to more.
func expenseFields(more map[string]any) map[string]any {
	fields := map[string]any{
		"name":          text("What was paid for"),
		"amount":        text("THB, more than 0, at most 2 decimals, such as 65 or 65.50"),
		"date":          text("YYYY-MM-DD. A new expense is today's without one."),
		"category":      text("Name of a category"),
		"paymentMethod": text("Name of a payment method"),
		"paid":          map[string]any{"type": "boolean"},
		"note":          text("A note"),
	}
	for name, schema := range more {
		fields[name] = schema
	}
	return fields
}

func (s *Service) propose(ctx context.Context, userID, conversationID string, call ToolCall) (*entity.Proposal, error) {
	var proposed entity.Proposal
	var err error
	switch call.Name {
	case toolDeleteExpense, toolDeleteCategory, toolDeletePaymentMethod, toolDeleteFixedCost,
		toolDeleteIncome, toolDeleteOccurrence:
		proposed, err = s.proposeDelete(ctx, userID, conversationID, call)
	case toolCreateExpense, toolUpdateExpense:
		proposed, err = s.proposeExpense(ctx, userID, conversationID, call)
	case toolCreateCategory, toolUpdateCategory, toolCreatePaymentMethod, toolUpdatePaymentMethod:
		proposed, err = s.proposeLabel(ctx, userID, conversationID, call)
	case toolUpdateOccurrence:
		proposed, err = s.proposeOccurrence(ctx, userID, conversationID, call.Arguments)
	default:
		proposed, err = s.proposeRecurring(ctx, userID, conversationID, call)
	}
	// These are for the model to put right.
	if slices.ContainsFunc([]error{
		proposal.ErrUnknownExpense, proposal.ErrUnknownCategory, proposal.ErrUnknownPaymentMethod,
		proposal.ErrUnknownFixedCost, proposal.ErrUnknownIncome, proposal.ErrNoOccurrence,
		proposal.ErrNameTaken, proposal.ErrNothingChanges, proposal.ErrInvalidValue, proposal.ErrDeleteCount,
	}, func(known error) bool { return errors.Is(err, known) }) {
		return nil, fmt.Errorf("%w: %w", errBadArguments, err)
	}
	if err != nil {
		return nil, err
	}
	return &proposed, nil
}

// parseAmount reads an amount of money a tool was given.
func parseAmount(text string) (decimal.Decimal, error) {
	amount, ok := money.Parse(text)
	if !ok {
		return amount, fmt.Errorf("%w: amount must be more than 0 with at most 2 decimals", errBadArguments)
	}
	return amount, nil
}

func (s *Service) proposeExpense(ctx context.Context, userID, conversationID string, call ToolCall) (entity.Proposal, error) {
	var args struct {
		ID                                 string
		Name, Amount, Date, Category, Note *string
		PaymentMethod                      *string
		Paid                               *bool
	}
	if err := arguments(call.Arguments, &args); err != nil {
		return entity.Proposal{}, err
	}
	if call.Name == toolCreateExpense {
		args.ID = ""
	} else if !uuidShape.MatchString(args.ID) {
		return entity.Proposal{}, proposal.ErrUnknownExpense
	}
	change := proposal.ExpenseChange{
		Name: args.Name, Category: args.Category, PaymentMethod: args.PaymentMethod, Paid: args.Paid, Note: args.Note,
	}
	if args.Amount != nil {
		amount, err := parseAmount(*args.Amount)
		if err != nil {
			return entity.Proposal{}, err
		}
		change.Amount = &amount
	}
	if args.Date != nil {
		day, err := time.Parse(time.DateOnly, *args.Date)
		if err != nil || day.Year() < 1 {
			return entity.Proposal{}, fmt.Errorf("%w: date must be YYYY-MM-DD", errBadArguments)
		}
		change.Date = &day
	}
	return s.proposals.ProposeExpense(ctx, userID, conversationID, args.ID, change)
}

func (s *Service) proposeLabel(ctx context.Context, userID, conversationID string, call ToolCall) (entity.Proposal, error) {
	var args struct{ Name, NewName string }
	if err := arguments(call.Arguments, &args); err != nil {
		return entity.Proposal{}, err
	}
	propose := s.proposals.ProposeCategory
	if call.Name == toolCreatePaymentMethod || call.Name == toolUpdatePaymentMethod {
		propose = s.proposals.ProposePaymentMethod
	}
	if call.Name == toolCreateCategory || call.Name == toolCreatePaymentMethod {
		args.NewName = ""
	} else if strings.TrimSpace(args.NewName) == "" {
		return entity.Proposal{}, fmt.Errorf("%w: give newName", errBadArguments)
	}
	return propose(ctx, userID, conversationID, args.Name, args.NewName)
}

func (s *Service) proposeRecurring(ctx context.Context, userID, conversationID string, call ToolCall) (entity.Proposal, error) {
	var args struct {
		ID               string
		Name, Amount     *string
		InstallmentCount *int
	}
	if err := arguments(call.Arguments, &args); err != nil {
		return entity.Proposal{}, err
	}
	change := proposal.RecurringChange{Name: args.Name, InstallmentCount: args.InstallmentCount}
	if args.Amount != nil {
		amount, err := parseAmount(*args.Amount)
		if err != nil {
			return entity.Proposal{}, err
		}
		change.Amount = &amount
	}
	propose, unknown := s.proposals.ProposeFixedCost, proposal.ErrUnknownFixedCost
	if call.Name == toolCreateIncome || call.Name == toolUpdateIncome {
		propose, unknown = s.proposals.ProposeIncome, proposal.ErrUnknownIncome
	}
	if call.Name == toolCreateFixedCost || call.Name == toolCreateIncome {
		args.ID = ""
	} else if !uuidShape.MatchString(args.ID) {
		return entity.Proposal{}, unknown
	}
	return propose(ctx, userID, conversationID, args.ID, change)
}

func (s *Service) proposeOccurrence(ctx context.Context, userID, conversationID, raw string) (entity.Proposal, error) {
	var args struct {
		FixedCostID, Month string
		ActualAmount       *string
		Paid               *bool
	}
	if err := arguments(raw, &args); err != nil {
		return entity.Proposal{}, err
	}
	if !uuidShape.MatchString(args.FixedCostID) {
		return entity.Proposal{}, proposal.ErrNoOccurrence
	}
	change := proposal.OccurrenceChange{SetActualAmount: args.ActualAmount != nil, Paid: args.Paid}
	// An empty amount goes back to the estimate.
	if args.ActualAmount != nil && *args.ActualAmount != "" {
		amount, err := parseAmount(*args.ActualAmount)
		if err != nil {
			return entity.Proposal{}, err
		}
		change.ActualAmount = &amount
	}
	var month *valueobject.Month
	if args.Month != "" {
		wanted, err := parseMonth(args.Month)
		if err != nil {
			return entity.Proposal{}, err
		}
		month = &wanted
	}
	return s.proposals.ProposeOccurrence(ctx, userID, conversationID, args.FixedCostID, month, change)
}

func (s *Service) proposeDelete(ctx context.Context, userID, conversationID string, call ToolCall) (entity.Proposal, error) {
	var args struct {
		IDs, Names, FixedCostIDs []string
		Month                    string
	}
	if err := arguments(call.Arguments, &args); err != nil {
		return entity.Proposal{}, err
	}
	var kind string
	var keys []string
	var unknown error
	switch call.Name {
	case toolDeleteCategory:
		return s.proposals.ProposeDelete(ctx, userID, conversationID, entity.ProposalCategory, args.Names)
	case toolDeletePaymentMethod:
		return s.proposals.ProposeDelete(ctx, userID, conversationID, entity.ProposalPaymentMethod, args.Names)
	case toolDeleteExpense:
		kind, keys, unknown = entity.ProposalExpense, args.IDs, proposal.ErrUnknownExpense
	case toolDeleteFixedCost:
		kind, keys, unknown = entity.ProposalFixedCost, args.IDs, proposal.ErrUnknownFixedCost
	case toolDeleteIncome:
		kind, keys, unknown = entity.ProposalIncome, args.IDs, proposal.ErrUnknownIncome
	case toolDeleteOccurrence:
		keys, unknown = args.FixedCostIDs, proposal.ErrNoOccurrence
	}
	if slices.ContainsFunc(keys, func(id string) bool { return !uuidShape.MatchString(id) }) {
		return entity.Proposal{}, unknown
	}
	if call.Name != toolDeleteOccurrence {
		return s.proposals.ProposeDelete(ctx, userID, conversationID, kind, keys)
	}
	var month *valueobject.Month
	if args.Month != "" {
		wanted, err := parseMonth(args.Month)
		if err != nil {
			return entity.Proposal{}, err
		}
		month = &wanted
	}
	return s.proposals.ProposeClearOccurrences(ctx, userID, conversationID, month, keys)
}

// cardNote tells the model what an earlier message of its showed, and what became of it.
func cardNote(p entity.Proposal) string {
	if p.Action == entity.ActionDelete {
		names := make([]string, len(p.Deletes))
		for i, t := range p.Deletes {
			names[i] = t.Values.Name
		}
		return fmt.Sprintf("(A confirmation card was shown to delete %s records %q. Its status: %s.)",
			p.Entity, strings.Join(names, ", "), p.Status)
	}
	what := p.After.Name
	switch p.Entity {
	case entity.ProposalExpense:
		what += " " + p.After.Amount.StringFixed(2) + " THB on " + p.After.Date.Format(time.DateOnly)
	case entity.ProposalFixedCost, entity.ProposalIncome:
		what += " " + p.After.Amount.StringFixed(2) + " THB a month"
	case entity.ProposalOccurrence:
		what += " in " + p.After.Month.String()
	}
	return fmt.Sprintf("(A confirmation card was shown to %s the %s %q. Its status: %s.)", p.Action, p.Entity, what, p.Status)
}
