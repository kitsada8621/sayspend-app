package chat

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/usecase/proposal"
)

// The tools that propose a change. They write a Proposal and nothing else.
const (
	toolCreateExpense  = "propose_create_expense"
	toolUpdateExpense  = "propose_update_expense"
	toolCreateCategory = "propose_create_category"
	toolUpdateCategory = "propose_update_category"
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
	var args struct {
		ID, NewName                        string
		Name, Amount, Date, Category, Note *string
		PaymentMethod                      *string
		Paid                               *bool
	}
	if err := arguments(call.Arguments, &args); err != nil {
		return nil, err
	}
	var proposed entity.Proposal
	var err error
	switch call.Name {
	case toolCreateCategory, toolUpdateCategory:
		name := ""
		if args.Name != nil {
			name = *args.Name
		}
		if call.Name == toolUpdateCategory && strings.TrimSpace(args.NewName) == "" {
			return nil, fmt.Errorf("%w: give newName", errBadArguments)
		}
		if call.Name == toolCreateCategory {
			args.NewName = ""
		}
		proposed, err = s.proposals.ProposeCategory(ctx, userID, conversationID, name, args.NewName)
	default:
		if call.Name == toolCreateExpense {
			args.ID = ""
		} else if args.ID == "" || !uuidShape.MatchString(args.ID) {
			return nil, fmt.Errorf("%w: %w", errBadArguments, proposal.ErrUnknownExpense)
		}
		change := proposal.ExpenseChange{
			Name: args.Name, Category: args.Category, PaymentMethod: args.PaymentMethod, Paid: args.Paid, Note: args.Note,
		}
		if args.Amount != nil {
			amount, ok := money.Parse(*args.Amount)
			if !ok {
				return nil, fmt.Errorf("%w: amount must be more than 0 with at most 2 decimals", errBadArguments)
			}
			change.Amount = &amount
		}
		if args.Date != nil {
			day, parseErr := time.Parse(time.DateOnly, *args.Date)
			if parseErr != nil || day.Year() < 1 {
				return nil, fmt.Errorf("%w: date must be YYYY-MM-DD", errBadArguments)
			}
			change.Date = &day
		}
		proposed, err = s.proposals.ProposeExpense(ctx, userID, conversationID, args.ID, change)
	}
	// These are for the model to put right.
	if slices.ContainsFunc([]error{
		proposal.ErrUnknownExpense, proposal.ErrUnknownCategory, proposal.ErrUnknownPaymentMethod,
		proposal.ErrNameTaken, proposal.ErrNothingChanges, proposal.ErrInvalidValue,
	}, func(known error) bool { return errors.Is(err, known) }) {
		return nil, fmt.Errorf("%w: %w", errBadArguments, err)
	}
	if err != nil {
		return nil, err
	}
	return &proposed, nil
}

// cardNote tells the model what an earlier message of its showed, and what became of it.
func cardNote(p entity.Proposal) string {
	what := p.After.Name
	if p.Entity == entity.ProposalExpense {
		what += " " + p.After.Amount.StringFixed(2) + " THB on " + p.After.Date.Format(time.DateOnly)
	}
	return fmt.Sprintf("(A confirmation card was shown to %s the %s %q. Its status: %s.)", p.Action, p.Entity, what, p.Status)
}
