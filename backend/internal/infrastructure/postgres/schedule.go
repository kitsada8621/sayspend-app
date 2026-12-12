package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// querier is what the pool and a transaction both do.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// scheduleTables names where the periods and amount versions of an Income or a Fixed Cost
// are kept. Its values are the constants below, never input, so they are safe in a statement.
type scheduleTables struct {
	owner, periods, versions, key string
}

var (
	incomeSchedules    = scheduleTables{owner: "incomes", periods: "income_periods", versions: "income_versions", key: "income_id"}
	fixedCostSchedules = scheduleTables{owner: "fixed_costs", periods: "fixed_cost_periods", versions: "fixed_cost_versions", key: "fixed_cost_id"}
)

// inMonths returns, for each Month of months, the period and amount of then of each of a
// User's that is Active in it. Deleted ones are included.
func (t scheduleTables) inMonths(ctx context.Context, pool *pgxpool.Pool, userID string,
	months []valueobject.Month) (map[valueobject.Month][]*monthcalc.Recurring, error) {
	rows, err := pool.Query(ctx, `SELECT m.month, p.from_month, p.to_month, v.effective_from, v.amount
		FROM unnest($2::date[]) AS m(month)
		JOIN `+t.owner+` o ON o.user_id = $1
		JOIN `+t.periods+` p ON p.`+t.key+` = o.id AND p.from_month <= m.month AND (p.to_month IS NULL OR p.to_month >= m.month)
		CROSS JOIN LATERAL (SELECT effective_from, amount FROM `+t.versions+`
			WHERE `+t.key+` = o.id AND effective_from <= m.month ORDER BY effective_from DESC LIMIT 1) v`,
		userID, firstDays(months))
	if err != nil {
		return nil, err
	}
	found := make(map[valueobject.Month][]*monthcalc.Recurring, len(months))
	var month, from, effective time.Time
	var to *time.Time
	var amount decimal.Decimal
	_, err = pgx.ForEachRow(rows, []any{&month, &from, &to, &effective, &amount}, func() error {
		m := monthOf(month)
		found[m] = append(found[m], &monthcalc.Recurring{
			Periods:  []monthcalc.Period{period(from, to)},
			Versions: []monthcalc.Version{{From: monthOf(effective), Satang: money.Satang(amount)}},
		})
		return nil
	})
	return found, err
}

// load fills in the periods and versions of the schedules in byID with one query each.
func (t scheduleTables) load(ctx context.Context, db querier, byID map[string]*monthcalc.Recurring) error {
	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}

	rows, err := db.Query(ctx, "SELECT "+t.key+", from_month, to_month FROM "+t.periods+
		" WHERE "+t.key+" = ANY($1) ORDER BY "+t.key+", from_month", ids)
	if err != nil {
		return err
	}
	var id string
	var from time.Time
	var to *time.Time
	if _, err := pgx.ForEachRow(rows, []any{&id, &from, &to}, func() error {
		byID[id].Periods = append(byID[id].Periods, period(from, to))
		return nil
	}); err != nil {
		return err
	}

	rows, err = db.Query(ctx, "SELECT "+t.key+", effective_from, amount FROM "+t.versions+
		" WHERE "+t.key+" = ANY($1) ORDER BY "+t.key+", effective_from", ids)
	if err != nil {
		return err
	}
	var amount decimal.Decimal
	_, err = pgx.ForEachRow(rows, []any{&id, &from, &amount}, func() error {
		byID[id].Versions = append(byID[id].Versions, monthcalc.Version{From: monthOf(from), Satang: money.Satang(amount)})
		return nil
	})
	return err
}

// insert writes every period and version of id in one round trip.
func (t scheduleTables) insert(ctx context.Context, tx pgx.Tx, id string, schedule monthcalc.Recurring) error {
	batch := &pgx.Batch{}
	for _, p := range schedule.Periods {
		from, _ := p.From.Days()
		var to *time.Time
		if p.To != nil {
			first, _ := p.To.Days()
			to = &first
		}
		batch.Queue("INSERT INTO "+t.periods+" ("+t.key+", from_month, to_month) VALUES ($1, $2, $3)", id, from, to)
	}
	for _, v := range schedule.Versions {
		from, _ := v.From.Days()
		batch.Queue("INSERT INTO "+t.versions+" ("+t.key+", effective_from, amount) VALUES ($1, $2, $3)",
			id, from, money.FromSatang(v.Satang))
	}
	return tx.SendBatch(ctx, batch).Close()
}

// replace writes schedule in place of what id has.
func (t scheduleTables) replace(ctx context.Context, tx pgx.Tx, id string, schedule monthcalc.Recurring) error {
	for _, table := range []string{t.periods, t.versions} {
		if _, err := tx.Exec(ctx, "DELETE FROM "+table+" WHERE "+t.key+" = $1", id); err != nil {
			return err
		}
	}
	return t.insert(ctx, tx, id, schedule)
}

func firstDays(months []valueobject.Month) []time.Time {
	days := make([]time.Time, len(months))
	for i, m := range months {
		days[i], _ = m.Days()
	}
	return days
}

func monthOf(day time.Time) valueobject.Month {
	return valueobject.Month{Year: day.Year(), Month: day.Month()}
}

func period(from time.Time, to *time.Time) monthcalc.Period {
	p := monthcalc.Period{From: monthOf(from)}
	if to != nil {
		last := monthOf(*to)
		p.To = &last
	}
	return p
}
