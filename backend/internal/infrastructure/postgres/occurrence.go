package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// paidMonths selects, for the Fixed Cost o, the Months whose Occurrence has a paid Expense and in
// which it was Active. An Expense left in a Month that a later change took out of every
// period counts for nothing.
const paidMonths = ` FROM expenses t WHERE t.occurrence_fixed_cost_id = o.id AND t.paid AND EXISTS (
	SELECT 1 FROM fixed_cost_periods a WHERE a.fixed_cost_id = o.id
		AND t.occurrence_month >= a.from_month AND (a.to_month IS NULL OR t.occurrence_month <= a.to_month))`

// InMonth returns, for each Fixed Cost Active in m, what tells its Occurrence of then, oldest
// Fixed Cost first. See fixedcost.Repository.
func (r *FixedCostRepository) InMonth(ctx context.Context, userID string, m valueobject.Month) ([]monthcalc.FixedCost, error) {
	found, err := fixedCostsInMonths(ctx, r.pool, userID, []valueobject.Month{m}, nil)
	return found[m], err
}

// InMonths is InMonth of several Months in one query. See month.FixedCosts.
func (r *FixedCostRepository) InMonths(ctx context.Context, userID string,
	months []valueobject.Month) (map[valueobject.Month][]monthcalc.FixedCost, error) {
	return fixedCostsInMonths(ctx, r.pool, userID, months, nil)
}

// A non-nil ids keeps those Fixed Costs only.
func fixedCostsInMonths(ctx context.Context, db querier, userID string, months []valueobject.Month,
	ids []string) (map[valueobject.Month][]monthcalc.FixedCost, error) {
	rows, err := db.Query(ctx, `SELECT m.month, o.id, o.name, o.installment_count, p.from_month, p.to_month, v.effective_from, v.amount,
			c.paid_before, c.paid_in_all, coalesce(r.id::text, ''), coalesce(r.paid, false)
		FROM unnest($2::date[]) AS m(month)
		JOIN fixed_costs o ON o.user_id = $1 AND ($3::uuid[] IS NULL OR o.id = ANY($3))
		JOIN fixed_cost_periods p ON p.fixed_cost_id = o.id AND p.from_month <= m.month AND (p.to_month IS NULL OR p.to_month >= m.month)
		CROSS JOIN LATERAL (SELECT effective_from, amount FROM fixed_cost_versions
			WHERE fixed_cost_id = o.id AND effective_from <= m.month ORDER BY effective_from DESC LIMIT 1) v
		CROSS JOIN LATERAL (SELECT count(*) FILTER (WHERE t.occurrence_month < m.month) AS paid_before, count(*) AS paid_in_all`+paidMonths+`) c
		LEFT JOIN expenses r ON r.occurrence_fixed_cost_id = o.id AND r.occurrence_month = m.month
		ORDER BY o.created_at, o.id`, userID, firstDays(months), ids)
	if err != nil {
		return nil, err
	}
	found := make(map[valueobject.Month][]monthcalc.FixedCost, len(months))
	var f monthcalc.FixedCost
	var month, from, effective time.Time
	var to *time.Time
	var amount decimal.Decimal
	_, err = pgx.ForEachRow(rows, []any{&month, &f.ID, &f.Name, &f.InstallmentCount, &from, &to, &effective, &amount,
		&f.PaidBefore, &f.PaidInAll, &f.ExpenseID, &f.Paid}, func() error {
		one := f
		one.Schedule = monthcalc.Recurring{
			Periods:  []monthcalc.Period{period(from, to)},
			Versions: []monthcalc.Version{{From: monthOf(effective), Satang: money.Satang(amount)}},
		}
		m := monthOf(month)
		found[m] = append(found[m], one)
		return nil
	})
	return found, err
}
