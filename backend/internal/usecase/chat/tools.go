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
	"github.com/kitsada8621/sayspend-app/internal/usecase/proposal"
)

const (
	toolMonthSummary = "get_month_summary"
	toolListExpenses = "list_expenses"
	toolSpending     = "get_spending_by_category"
	toolFixedCosts   = "list_fixed_costs"
	toolOccurrences  = "list_occurrences"
	toolIncomes      = "list_incomes"
	toolCategories   = "list_categories"
	toolMethods      = "list_payment_methods"
	toolSearch       = "search_conversations"
	// Items given to the model per call.
	toolPageSize = 100
)

// The tools read, or propose a change the User has to confirm. None takes a User: that comes from the request alone.
var tools = []Tool{
	{
		Name: toolMonthSummary,
		Description: "Totals of one month in THB: income, expense (the recorded expenses), spending (equals expense), " +
			"leftover (income minus spending) and fixedCostUnrecorded (fixed costs not yet recorded as expenses; " +
			"information only, not in leftover). For a future month it is a forecast.",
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
			"page":  pageNumber(),
		}),
	},
	{
		Name: toolSpending,
		Description: "Recorded expenses added up per category in THB, largest first, with their total. " +
			"The entry without a category is the expenses that have none. Fixed Costs are not included. " +
			"Give month, or both from and to; with neither it is the current month.",
		Parameters: object(map[string]any{
			"month": text("YYYY-MM"),
			"from":  text("YYYY-MM-DD"),
			"to":    text("YYYY-MM-DD"),
		}),
	},
	{
		Name: toolFixedCosts,
		Description: "Fixed Costs, with their amount in THB per month as of the current month and their installments. " +
			"Active is whether one is switched on.",
		Parameters: object(map[string]any{"page": pageNumber()}),
	},
	{
		Name: toolOccurrences,
		Description: "The Occurrences of one month: each Fixed Cost that appears in it, with the amount that " +
			"in THB, whether an Expense records it, and whether that Expense is paid. A Fixed Cost is a reminder: " +
			"an Occurrence takes no money off the User until they record it as an Expense.",
		Parameters: object(map[string]any{
			"month": text("YYYY-MM. Leave out for the current month."),
			"page":  pageNumber(),
		}),
	},
	{
		Name: toolIncomes,
		Description: "Monthly Incomes, with their amount in THB as of the current month. " +
			"Active is whether one counts in the current month.",
		Parameters: object(map[string]any{"page": pageNumber()}),
	},
	{
		Name:        toolCategories,
		Description: "Names of the User's expense categories.",
		Parameters:  object(map[string]any{"page": pageNumber()}),
	},
	{
		Name:        toolMethods,
		Description: "Names of the User's payment methods.",
		Parameters:  object(map[string]any{"page": pageNumber()}),
	},
	{
		Name: toolCreateExpense,
		Description: "Proposes a new expense. The User sees a card and nothing is saved until they confirm it. " +
			"A category that does not exist yet is created with it. A payment method has to exist.",
		Parameters: object(expenseFields(nil), "name", "amount"),
	},
	{
		Name: toolUpdateExpense,
		Description: "Proposes a change to an expense. Give its id from list_expenses and only the fields that change. " +
			"An empty category or paymentMethod removes it. Nothing is saved until the User confirms.",
		Parameters: object(expenseFields(map[string]any{"id": text("From list_expenses")}), "id"),
	},
	{
		Name: toolRecordOccurrence,
		Description: "Proposes to record one Occurrence of a Fixed Cost as an expense, for when the User says they " +
			"paid it. Take fixedCostId and month from list_occurrences; it has to be one that is not recorded yet. " +
			"The expense takes the amount of the Occurrence, today's date and is paid unless you say otherwise. " +
			"Nothing is saved until the User confirms.",
		Parameters: object(map[string]any{
			"fixedCostId": text("From list_occurrences"),
			"month":       text("YYYY-MM of the Occurrence. Leave out for the current month."),
			"amount":      text("THB, if it differs from the Occurrence"),
			"date":        text("YYYY-MM-DD of the expense, which may differ from the month of the Occurrence"),
			"paid":        map[string]any{"type": "boolean"},
			"note":        text("A note"),
		}, "fixedCostId"),
	},
	{
		Name:        toolCreateCategory,
		Description: "Proposes a new expense category. Nothing is saved until the User confirms.",
		Parameters:  object(map[string]any{"name": text("The new category")}, "name"),
	},
	{
		Name:        toolUpdateCategory,
		Description: "Proposes a new name for an expense category. Nothing is saved until the User confirms.",
		Parameters: object(map[string]any{
			"name":    text("The category as it is called now"),
			"newName": text("What it should be called"),
		}, "name", "newName"),
	},
	{
		Name:        toolCreatePaymentMethod,
		Description: "Proposes a new payment method. Nothing is saved until the User confirms.",
		Parameters:  object(map[string]any{"name": text("The new payment method")}, "name"),
	},
	{
		Name:        toolUpdatePaymentMethod,
		Description: "Proposes a new name for a payment method. Nothing is saved until the User confirms.",
		Parameters: object(map[string]any{
			"name":    text("The payment method as it is called now"),
			"newName": text("What it should be called"),
		}, "name", "newName"),
	},
	{
		Name: toolCreateFixedCost,
		Description: "Proposes a new Fixed Cost, which counts from the current month on. " +
			"Nothing is saved until the User confirms.",
		Parameters: object(recurringFields(map[string]any{"installmentCount": installmentCount()}), "name", "amount"),
	},
	{
		Name: toolUpdateFixedCost,
		Description: "Proposes a change to a Fixed Cost. Give its id from list_fixed_costs and only the fields " +
			"that change. A new amount applies from the current month on. Nothing is saved until the User confirms.",
		Parameters: object(recurringFields(map[string]any{
			"id":               text("From list_fixed_costs"),
			"installmentCount": installmentCount(),
		}), "id"),
	},
	{
		Name: toolCreateIncome,
		Description: "Proposes a new monthly Income, which counts from the current month on. " +
			"Nothing is saved until the User confirms.",
		Parameters: object(recurringFields(map[string]any{}), "name", "amount"),
	},
	{
		Name: toolUpdateIncome,
		Description: "Proposes a change to an Income. Give its id from list_incomes and only the fields that " +
			"change. A new amount applies from the current month on. Nothing is saved until the User confirms.",
		Parameters: object(recurringFields(map[string]any{"id": text("From list_incomes")}), "id"),
	},
	deleteTool(toolDeleteExpense, "expenses", "ids", "From list_expenses"),
	deleteTool(toolDeleteFixedCost, "Fixed Costs, which keep counting in the months up to the current one",
		"ids", "From list_fixed_costs"),
	deleteTool(toolDeleteIncome, "Incomes, which keep counting in the months before the current one",
		"ids", "From list_incomes"),
	deleteTool(toolDeleteCategory, "expense categories, whose expenses are kept without a category",
		"names", "Category names"),
	deleteTool(toolDeletePaymentMethod, "payment methods, whose expenses are kept without one",
		"names", "Payment method names"),
	{
		Name: toolSearch,
		Description: "Searches the messages of the User's other conversations for a piece of text, ignoring " +
			"case, newest first. It matches the exact characters, not the meaning, so search one short word " +
			"or phrase and try another wording if nothing is found. " +
			"What was said then may be out of date: take numbers from the other tools.",
		Parameters: object(map[string]any{
			"text": text("What to look for"),
			"page": pageNumber(),
		}, "text"),
	},
}

const deleteRule = "All of them are listed on one card, and nothing is deleted until the User confirms twice."

// deleteTool proposes to delete records of one kind, listed in the argument field.
func deleteTool(name, what, field, description string) Tool {
	return Tool{
		Name:        name,
		Description: "Proposes to delete " + what + ". " + deleteRule,
		Parameters:  object(map[string]any{field: list(description)}, field),
	}
}

func list(description string) map[string]any {
	return map[string]any{
		"type": "array", "items": map[string]any{"type": "string"}, "description": description,
		"minItems": 1, "maxItems": proposal.MaxDeleteTargets,
	}
}

func pageNumber() map[string]any { return map[string]any{"type": "integer", "minimum": 1} }

// recurringFields is the schema of what an Income or a Fixed Cost holds, added to more.
func recurringFields(more map[string]any) map[string]any {
	more["name"] = text("What it is called")
	more["amount"] = text("THB per month, more than 0, at most 2 decimals")
	return more
}

func installmentCount() map[string]any {
	return map[string]any{
		"type": "integer", "minimum": 0, "maximum": entity.MaxInstallmentCount,
		"description": "Number of paid installments that end it. 0 for no end.",
	}
}

func object(properties map[string]any, required ...string) map[string]any {
	schema := map[string]any{"type": "object", "properties": properties}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func text(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

// badArguments is told to the model, which may then try again.
var errBadArguments = errors.New("invalid arguments")

// call runs a tool for userID, replying in conversationID. It returns what the model is told,
// and the Proposal to show when the tool made one.
func (s *Service) call(ctx context.Context, userID, conversationID string, call ToolCall) (string, *entity.Proposal, error) {
	var result any
	var err error
	var proposed *entity.Proposal
	switch call.Name {
	case toolRecordOccurrence, toolCreateExpense, toolUpdateExpense, toolCreateCategory, toolUpdateCategory,
		toolCreatePaymentMethod, toolUpdatePaymentMethod, toolCreateFixedCost, toolUpdateFixedCost,
		toolCreateIncome, toolUpdateIncome,
		toolDeleteExpense, toolDeleteCategory, toolDeletePaymentMethod, toolDeleteFixedCost,
		toolDeleteIncome:
		proposed, err = s.propose(ctx, userID, conversationID, call)
		result = map[string]string{"result": "The User now sees a confirmation card. Nothing is saved until they confirm it."}
	case toolMonthSummary:
		result, err = s.monthSummary(ctx, userID, call.Arguments)
	case toolListExpenses:
		result, err = s.listExpenses(ctx, userID, call.Arguments)
	case toolSpending:
		result, err = s.spendingByCategory(ctx, userID, call.Arguments)
	case toolFixedCosts:
		result, err = s.listFixedCosts(ctx, userID, call.Arguments)
	case toolOccurrences:
		result, err = s.listOccurrences(ctx, userID, call.Arguments)
	case toolIncomes:
		result, err = s.listIncomes(ctx, userID, call.Arguments)
	case toolCategories:
		result, err = listLabels(ctx, s.readers.Categories, "categories", userID, call.Arguments)
	case toolMethods:
		result, err = listLabels(ctx, s.readers.PaymentMethods, "paymentMethods", userID, call.Arguments)
	case toolSearch:
		result, err = s.searchConversations(ctx, userID, conversationID, call.Arguments)
	default:
		err = fmt.Errorf("%w: no such tool", errBadArguments)
	}
	if errors.Is(err, errBadArguments) {
		result, err = map[string]string{"error": err.Error()}, nil
	}
	if err != nil {
		return "", nil, fmt.Errorf("run tool %s: %w", call.Name, err)
	}
	raw, err := json.Marshal(result)
	if err != nil {
		return "", nil, fmt.Errorf("encode tool result: %w", err)
	}
	return string(raw), proposed, nil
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

// parseDays reads the ends of a range of days. An empty one stays zero.
func parseDays(from, to string) (first, last time.Time, err error) {
	for _, end := range []struct {
		text string
		into *time.Time
	}{{from, &first}, {to, &last}} {
		if end.text == "" {
			continue
		}
		day, err := time.Parse(time.DateOnly, end.text)
		if err != nil || day.Year() < 1 {
			return first, last, fmt.Errorf("%w: from and to must be YYYY-MM-DD", errBadArguments)
		}
		*end.into = day
	}
	return first, last, nil
}

// monthOrCurrent parses the month a tool was given, the current one when it was given none.
func (s *Service) monthOrCurrent(text string) (valueobject.Month, error) {
	if text == "" {
		return s.clock.CurrentMonth(), nil
	}
	return parseMonth(text)
}

func (s *Service) spendingByCategory(ctx context.Context, userID, raw string) (any, error) {
	var args struct{ Month, From, To string }
	if err := arguments(raw, &args); err != nil {
		return nil, err
	}
	from, to, err := parseDays(args.From, args.To)
	if err != nil {
		return nil, err
	}
	if args.Month != "" || args.From == "" && args.To == "" {
		wanted, err := s.monthOrCurrent(args.Month)
		if err != nil {
			return nil, err
		}
		from, to = wanted.Days()
	} else if from.IsZero() || to.IsZero() || to.Before(from) {
		return nil, fmt.Errorf("%w: give both from and to, from not after to", errBadArguments)
	}
	spending, err := s.readers.Months.SpendingByCategory(ctx, userID, from, to)
	if err != nil {
		return nil, err
	}
	categories := make([]categoryTotal, len(spending.Categories))
	for i, c := range spending.Categories {
		categories[i] = categoryTotal{Category: c.CategoryName, Amount: c.Amount.StringFixed(2)}
	}
	return map[string]any{
		"from":        from.Format(time.DateOnly),
		"to":          to.Format(time.DateOnly),
		"categories":  categories,
		"totalAmount": spending.Total.StringFixed(2),
	}, nil
}

type categoryTotal struct {
	Category string `json:"category,omitempty"`
	Amount   string `json:"amount"`
}

func (s *Service) monthSummary(ctx context.Context, userID, raw string) (any, error) {
	var args struct{ Month string }
	if err := arguments(raw, &args); err != nil {
		return nil, err
	}
	wanted, err := s.monthOrCurrent(args.Month)
	if err != nil {
		return nil, err
	}
	summary, err := s.readers.Months.Summary(ctx, userID, wanted)
	if err != nil {
		return nil, err
	}
	amount := func(satang *big.Int) string { return money.FromSatang(satang).StringFixed(2) }
	return map[string]string{
		"month":               wanted.String(),
		"income":              amount(summary.Income),
		"expense":             amount(summary.Expense),
		"spending":            amount(summary.Spending),
		"leftover":            amount(summary.Leftover),
		"fixedCostUnrecorded": amount(summary.FixedCostUnrecorded),
	}, nil
}

type listedExpense struct {
	ID            string `json:"id"`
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
	query := expense.Query{Page: max(args.Page, 1), PageSize: toolPageSize}
	if args.Month != "" {
		wanted, err := parseMonth(args.Month)
		if err != nil {
			return nil, err
		}
		query.Month = &wanted
	} else {
		var err error
		if query.From, query.To, err = parseDays(args.From, args.To); err != nil {
			return nil, err
		}
	}
	found, err := s.readers.Expenses.List(ctx, userID, query)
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
			ID: e.ID, Name: e.Name, Amount: e.Amount.StringFixed(2), Date: e.Date.Format(time.DateOnly),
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
