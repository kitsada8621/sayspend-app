package proposal

import (
	"context"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/usecase/expense"
	"github.com/kitsada8621/sayspend-app/internal/usecase/label"
)

// applyCategory writes a Category Proposal and returns it with what was saved.
func applyCategory(ctx context.Context, userID string, p entity.Proposal, edit *Edit, categories *label.Service) (entity.Proposal, error) {
	if edit != nil {
		p.After.Name = edit.Name
	}
	if p.Action == entity.ActionCreate {
		created, err := categories.Create(ctx, userID, p.After.Name)
		p.After.Name = created.Name
		return p, err
	}
	renamed, err := categories.Rename(ctx, userID, p.TargetID, p.After.Name)
	if isNotFound(err) {
		return p, stale()
	}
	p.After.Name = renamed.Name
	return p, err
}

// applyExpense writes an Expense Proposal, and the Category it creates, and returns it with
// what was saved. A label that is gone is refused by the Expense service.
func applyExpense(ctx context.Context, userID string, p entity.Proposal, edit *Edit,
	expenses *expense.Service, categories *label.Service,
) (entity.Proposal, error) {
	var input expense.Input
	proposedCategory := p.NewCategory
	if edit != nil {
		input, p.NewCategory = *edit.Expense, edit.NewCategory
	} else {
		input = inputOf(p.After)
	}
	if p.Action == entity.ActionUpdate {
		current, err := expenses.Get(ctx, userID, p.TargetID)
		if isNotFound(err) {
			return p, stale()
		}
		if err != nil {
			return p, err
		}
		// Only what was proposed, or changed in the form, is written: the User may have
		// edited the rest meanwhile.
		what := changes(inputOf(*p.Before), inputOf(p.After)).or(changes(inputOf(p.After), input))
		what.category = what.category || proposedCategory != ""
		input = merge(inputOf(valuesOf(current)), input, what)
		// The card then shows what this change did, and nothing it did not.
		before := valuesOf(current)
		p.Before = &before
	}
	if p.NewCategory != "" {
		category, found, err := categories.FindByName(ctx, userID, p.NewCategory)
		if err == nil && !found {
			category, err = categories.Create(ctx, userID, p.NewCategory)
		}
		if err != nil {
			return p, err
		}
		input.CategoryID = category.ID
	}

	var saved entity.Expense
	var err error
	if p.Action == entity.ActionCreate {
		saved, err = expenses.Create(ctx, userID, input)
	} else {
		saved, err = expenses.Update(ctx, userID, p.TargetID, input)
		if isNotFound(err) {
			return p, stale()
		}
	}
	if err != nil {
		return p, err
	}
	p.After = valuesOf(saved)
	return p, nil
}

func valuesOf(e entity.Expense) entity.ProposedValues {
	return entity.ProposedValues{
		Name: e.Name, Amount: e.Amount, Date: e.Date, Category: e.Category, PaymentMethod: e.PaymentMethod,
		Paid: e.Paid, Note: e.Note,
	}
}

func inputOf(v entity.ProposedValues) expense.Input {
	return expense.Input{
		Name: v.Name, Amount: v.Amount, Date: v.Date, CategoryID: idOf(v.Category),
		PaymentMethodID: idOf(v.PaymentMethod), Paid: v.Paid, Note: v.Note,
	}
}

func idOf(l *entity.Label) string {
	if l == nil {
		return ""
	}
	return l.ID
}

// changed says which fields of an Expense a Proposal changes.
type changed struct {
	name, amount, date, category, paymentMethod, paid, note bool
}

func changes(before, after expense.Input) changed {
	return changed{
		name:          before.Name != after.Name,
		amount:        !before.Amount.Equal(after.Amount),
		date:          !before.Date.Equal(after.Date),
		category:      before.CategoryID != after.CategoryID,
		paymentMethod: before.PaymentMethodID != after.PaymentMethodID,
		paid:          before.Paid != after.Paid,
		note:          before.Note != after.Note,
	}
}

// or is the fields that either one changes.
func (c changed) or(other changed) changed {
	return changed{
		name: c.name || other.name, amount: c.amount || other.amount, date: c.date || other.date,
		category: c.category || other.category, paymentMethod: c.paymentMethod || other.paymentMethod,
		paid: c.paid || other.paid, note: c.note || other.note,
	}
}

// merge takes from proposed the fields that change, and the others from current.
func merge(current, proposed expense.Input, what changed) expense.Input {
	if what.name {
		current.Name = proposed.Name
	}
	if what.amount {
		current.Amount = proposed.Amount
	}
	if what.date {
		current.Date = proposed.Date
	}
	if what.category {
		current.CategoryID = proposed.CategoryID
	}
	if what.paymentMethod {
		current.PaymentMethodID = proposed.PaymentMethodID
	}
	if what.paid {
		current.Paid = proposed.Paid
	}
	if what.note {
		current.Note = proposed.Note
	}
	return current
}
