package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// tickedPaid selects, for the Fixed Cost o, the Months ticked paid in which it was Active. A
// tick left in a Month that a later change took out of every period counts for nothing.
const tickedPaid = ` FROM fixed_cost_occurrences t WHERE t.fixed_cost_id = o.id AND t.paid AND EXISTS (
	SELECT 1 FROM fixed_cost_periods a WHERE a.fixed_cost_id = o.id
		AND t.month >= a.from_month AND (a.to_month IS NULL OR t.month <= a.to_month))`

// InMonth returns, for each Fixed Cost Active in m, what tells its Occurrence of then, oldest
// Fixed Cost first. See month.FixedCosts and fixedcost.Repository.
func (r *FixedCostRepository) InMonth(ctx context.Context, userID string, m valueobject.Month) ([]monthcalc.FixedCost, error) {
	return fixedCostsInMonth(ctx, r.pool, userID, m, nil)
}

// A non-nil id keeps that Fixed Cost only.
func fixedCostsInMonth(ctx context.Context, db querier, userID string, m valueobject.Month, id *string) ([]monthcalc.FixedCost, error) {
	month, _ := m.Days()
	rows, err := db.Query(ctx, `SELECT o.id, o.name, o.installment_count, p.from_month, p.to_month, v.effective_from, v.amount,
			c.paid_before, c.paid_in_all, r.actual_amount, coalesce(r.paid, false)
		FROM fixed_costs o
		JOIN fixed_cost_periods p ON p.fixed_cost_id = o.id AND p.from_month <= $2 AND (p.to_month IS NULL OR p.to_month >= $2)
		CROSS JOIN LATERAL (SELECT effective_from, amount FROM fixed_cost_versions
			WHERE fixed_cost_id = o.id AND effective_from <= $2 ORDER BY effective_from DESC LIMIT 1) v
		CROSS JOIN LATERAL (SELECT count(*) FILTER (WHERE t.month < $2) AS paid_before, count(*) AS paid_in_all`+tickedPaid+`) c
		LEFT JOIN fixed_cost_occurrences r ON r.fixed_cost_id = o.id AND r.month = $2
		WHERE o.user_id = $1 AND ($3::uuid IS NULL OR o.id = $3)
		ORDER BY o.created_at, o.id`, userID, month, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (monthcalc.FixedCost, error) {
		var f monthcalc.FixedCost
		var from, effective time.Time
		var to *time.Time
		var amount decimal.Decimal
		var actual decimal.NullDecimal
		if err := row.Scan(&f.ID, &f.Name, &f.InstallmentCount, &from, &to, &effective, &amount,
			&f.PaidBefore, &f.PaidInAll, &actual, &f.Paid); err != nil {
			return f, err
		}
		f.Schedule = monthcalc.Recurring{
			Periods:  []monthcalc.Period{period(from, to)},
			Versions: []monthcalc.Version{{From: monthOf(effective), Satang: money.Satang(amount)}},
		}
		if actual.Valid {
			f.Actual = money.Satang(actual.Decimal)
		}
		return f, nil
	})
}

// ChangeOccurrence stores what change records for the Month m of a User's Fixed Cost, deleted
// or not, and returns how it then stands. See fixedcost.Repository.
func (r *FixedCostRepository) ChangeOccurrence(ctx context.Context, userID, id string, m valueobject.Month,
	change func(*monthcalc.FixedCost) error) (monthcalc.FixedCost, bool, error) {
	var changed monthcalc.FixedCost
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// The lock makes concurrent ticks and edits take turns, so the installment rule holds.
		if err := tx.QueryRow(ctx, "SELECT id FROM fixed_costs WHERE id = $1 AND user_id = $2 FOR UPDATE", id, userID).Scan(&id); err != nil {
			return err
		}
		read := func() (monthcalc.FixedCost, error) {
			found, err := fixedCostsInMonth(ctx, tx, userID, m, &id)
			if err != nil || len(found) == 0 {
				// Not Active in m: it has no period, so no Occurrence.
				return monthcalc.FixedCost{ID: id}, err
			}
			return found[0], nil
		}
		f, err := read()
		if err != nil {
			return err
		}
		if err := change(&f); err != nil {
			return err
		}

		month, _ := m.Days()
		if f.Actual == nil && !f.Paid {
			_, err = tx.Exec(ctx, "DELETE FROM fixed_cost_occurrences WHERE fixed_cost_id = $1 AND month = $2", id, month)
		} else {
			var actual decimal.NullDecimal
			if f.Actual != nil {
				actual = decimal.NewNullDecimal(money.FromSatang(f.Actual))
			}
			_, err = tx.Exec(ctx, `INSERT INTO fixed_cost_occurrences (fixed_cost_id, month, actual_amount, paid) VALUES ($1, $2, $3, $4)
				ON CONFLICT (fixed_cost_id, month) DO UPDATE SET actual_amount = excluded.actual_amount, paid = excluded.paid`,
				id, month, actual, f.Paid)
		}
		if err != nil {
			return err
		}
		changed, err = read()
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return monthcalc.FixedCost{}, false, nil
	}
	if err != nil {
		return monthcalc.FixedCost{}, false, err
	}
	return changed, true, nil
}
