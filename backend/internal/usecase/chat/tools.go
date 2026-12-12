package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
	"github.com/kitsada8621/sayspend-app/internal/usecase/expense"
)

const (
	toolMonthSummary = "get_month_summary"
	toolListExpenses = "list_expenses"
	// Expenses given to the model per call.
	expensePageSize = 100
)

// The tools only read. None takes a User: that comes from the request alone.
var tools = []Tool{
	{
		Name: toolMonthSummary,
		Description: "Totals of one month in THB: income, fixedCost, expense (the recorded expenses), " +
			"spending (fixedCost plus expense) and leftover (income minus spending). " +
			"For a future month it is a forecast.",
		Parameters: object(map[string]any{"month": text("YYYY-MM. Leave out for the current month.")}),
	},
	{
		Name: toolListExpenses,
		Description: "Recorded expenses, newest first, with how many there are and their total in THB. " +
			"Give month, or from and to; with neither it is the current month.",
		Parameters: object(map[string]any{
			"month": text("YYYY-MM"),
			"from":  text("YYYY-MM-DD"),
			"to":    text("YYYY-MM-DD"),
			"page":  map[string]any{"type": "integer", "minimum": 1},
		}),
	},
}

func object(properties map[string]any) map[string]any {
	return map[string]any{"type": "object", "properties": properties}
}

func text(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

// badArguments is told to the model, which may then try again.
var errBadArguments = errors.New("invalid arguments")

// call runs a tool for userID and returns what the model is told.
func (s *Service) call(ctx context.Context, userID string, call ToolCall) (string, error) {
	var result any
	var err error
	switch call.Name {
	case toolMonthSummary:
		result, err = s.monthSummary(ctx, userID, call.Arguments)
	case toolListExpenses:
		result, err = s.listExpenses(ctx, userID, call.Arguments)
	default:
		err = fmt.Errorf("%w: no such tool", errBadArguments)
	}
	if errors.Is(err, errBadArguments) {
		result, err = map[string]string{"error": err.Error()}, nil
	}
	if err != nil {
		return "", fmt.Errorf("run tool %s: %w", call.Name, err)
	}
	raw, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("encode tool result: %w", err)
	}
	return string(raw), nil
}

func arguments(raw string, into any) error {
	if raw == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(raw), into); err != nil {
		return errBadArguments
	}
	return nil
}

func parseMonth(text string) (valueobject.Month, error) {
	parsed, ok := valueobject.ParseMonth(text)
	if !ok {
		return valueobject.Month{}, fmt.Errorf("%w: month must be YYYY-MM", errBadArguments)
	}
	return parsed, nil
}

func (s *Service) monthSummary(ctx context.Context, userID, raw string) (any, error) {
	var args struct{ Month string }
	if err := arguments(raw, &args); err != nil {
		return nil, err
	}
	wanted := s.clock.CurrentMonth()
	if args.Month != "" {
		var err error
		if wanted, err = parseMonth(args.Month); err != nil {
			return nil, err
		}
	}
	summary, err := s.months.Summary(ctx, userID, wanted)
	if err != nil {
		return nil, err
	}
	amount := func(satang *big.Int) string { return money.FromSatang(satang).StringFixed(2) }
	return map[string]string{
		"month":     wanted.String(),
		"income":    amount(summary.Income),
		"fixedCost": amount(summary.FixedCost),
		"expense":   amount(summary.Expense),
		"spending":  amount(summary.Spending),
		"leftover":  amount(summary.Leftover),
	}, nil
}

type listedExpense struct {
	Name          string `json:"name"`
	Amount        string `json:"amount"`
	Date          string `json:"date"`
	Category      string `json:"category,omitempty"`
	PaymentMethod string `json:"paymentMethod,omitempty"`
	Paid          bool   `json:"paid"`
}

func (s *Service) listExpenses(ctx context.Context, userID, raw string) (any, error) {
	var args struct {
		Month, From, To string
		Page            int
	}
	if err := arguments(raw, &args); err != nil {
		return nil, err
	}
	query := expense.Query{Page: max(args.Page, 1), PageSize: expensePageSize}
	if args.Month != "" {
		wanted, err := parseMonth(args.Month)
		if err != nil {
			return nil, err
		}
		query.Month = &wanted
	} else {
		for _, end := range []struct {
			text string
			into *time.Time
		}{{args.From, &query.From}, {args.To, &query.To}} {
			if end.text == "" {
				continue
			}
			day, err := time.Parse(time.DateOnly, end.text)
			if err != nil || day.Year() < 1 {
				return nil, fmt.Errorf("%w: from and to must be YYYY-MM-DD", errBadArguments)
			}
			*end.into = day
		}
	}
	found, err := s.expenses.List(ctx, userID, query)
	if err != nil {
		return nil, err
	}
	name := func(label *entity.Label) string {
		if label == nil {
			return ""
		}
		return label.Name
	}
	listed := make([]listedExpense, len(found.Expenses))
	for i, e := range found.Expenses {
		listed[i] = listedExpense{
			Name: e.Name, Amount: e.Amount.StringFixed(2), Date: e.Date.Format(time.DateOnly),
			Category: name(e.Category), PaymentMethod: name(e.PaymentMethod), Paid: e.Paid,
		}
	}
	return map[string]any{
		"expenses":    listed,
		"page":        query.Page,
		"totalItems":  found.TotalItems,
		"totalAmount": found.TotalAmount.StringFixed(2),
	}, nil
}
