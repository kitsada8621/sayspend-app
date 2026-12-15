package proposal

import (
	"context"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/usecase/fixedcost"
	"github.com/kitsada8621/sayspend-app/internal/usecase/income"
)

// As for an Expense, an update writes only what was proposed, or changed in the form: the
// User may have edited the rest meanwhile. The card then shows what it held just before.

// applyFixedCost writes a Fixed Cost Proposal and returns it with what was saved.
func applyFixedCost(ctx context.Context, userID string, p entity.Proposal, edit *Edit,
	fixedCosts *fixedcost.Service,
) (entity.Proposal, error) {
	input := fixedcost.Input{Name: p.After.Name, Amount: p.After.Amount, InstallmentCount: p.After.InstallmentCount}
	if edit != nil {
		input = *edit.FixedCost
	}
	if p.Action == entity.ActionCreate {
		created, err := fixedCosts.Create(ctx, userID, input)
		p.After = fixedCostValues(created)
		return p, err
	}

	current, err := fixedCosts.Get(ctx, userID, p.TargetID)
	if isNotFound(err) {
		return p, stale()
	}
	if err != nil {
		return p, err
	}
	var changes fixedcost.Changes
	if input.Name != p.After.Name || p.After.Name != p.Before.Name {
		changes.Name = &input.Name
	}
	// An amount left alone adds no amount version.
	if !input.Amount.Equal(p.After.Amount) || !p.After.Amount.Equal(p.Before.Amount) {
		changes.Amount = &input.Amount
	}
	if !sameCount(input.InstallmentCount, p.After.InstallmentCount) || !sameCount(p.After.InstallmentCount, p.Before.InstallmentCount) {
		changes.SetInstallmentCount, changes.InstallmentCount = true, input.InstallmentCount
	}
	saved, err := fixedCosts.Update(ctx, userID, p.TargetID, changes)
	if isNotFound(err) {
		return p, stale()
	}
	before := fixedCostValues(current)
	p.Before, p.After = &before, fixedCostValues(saved)
	return p, err
}

// applyIncome writes an Income Proposal and returns it with what was saved.
func applyIncome(ctx context.Context, userID string, p entity.Proposal, edit *Edit,
	incomes *income.Service,
) (entity.Proposal, error) {
	name, amount := p.After.Name, p.After.Amount
	if edit != nil {
		name, amount = *edit.Income.Name, *edit.Income.Amount
	}
	if p.Action == entity.ActionCreate {
		created, err := incomes.Create(ctx, userID, name, amount)
		p.After = incomeValues(created)
		return p, err
	}

	current, err := incomes.Get(ctx, userID, p.TargetID)
	if isNotFound(err) {
		return p, stale()
	}
	if err != nil {
		return p, err
	}
	var changes income.Changes
	if name != p.After.Name || p.After.Name != p.Before.Name {
		changes.Name = &name
	}
	if !amount.Equal(p.After.Amount) || !p.After.Amount.Equal(p.Before.Amount) {
		changes.Amount = &amount
	}
	saved, err := incomes.Update(ctx, userID, p.TargetID, changes)
	if isNotFound(err) {
		return p, stale()
	}
	before := incomeValues(current)
	p.Before, p.After = &before, incomeValues(saved)
	return p, err
}

func fixedCostValues(f fixedcost.FixedCost) entity.ProposedValues {
	return entity.ProposedValues{Name: f.Name, Amount: f.Amount, InstallmentCount: f.InstallmentCount}
}

func incomeValues(i income.Income) entity.ProposedValues {
	return entity.ProposedValues{Name: i.Name, Amount: i.Amount}
}

func sameCount(a, b *int) bool {
	return a == b || a != nil && b != nil && *a == *b
}
