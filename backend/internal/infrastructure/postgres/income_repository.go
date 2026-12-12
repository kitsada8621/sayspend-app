package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/money"
	"github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
)

// IncomeRepository stores Incomes with their periods and amount versions.
type IncomeRepository struct {
	pool *pgxpool.Pool
}

// NewIncomeRepository returns a repository of Incomes on pool.
func NewIncomeRepository(pool *pgxpool.Pool) *IncomeRepository {
	return &IncomeRepository{pool: pool}
}

// querier is what the pool and a transaction both do.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// List returns a page of a User's Incomes. See income.Repository.
func (r *IncomeRepository) List(ctx context.Context, userID string, current valueobject.Month, active *bool, offset, limit int) ([]entity.Income, int, error) {
	month, _ := current.Days()
	const where = ` FROM incomes i WHERE i.user_id = $1 AND i.deleted_at IS NULL AND ($2::boolean IS NULL OR $2 = EXISTS (
		SELECT 1 FROM income_periods p
		WHERE p.income_id = i.id AND p.from_month <= $3 AND (p.to_month IS NULL OR p.to_month >= $3)))`

	var total int
	if err := r.pool.QueryRow(ctx, "SELECT count(*)"+where, userID, active, month).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx, "SELECT i.id, i.name"+where+" ORDER BY i.created_at, i.id LIMIT $4 OFFSET $5",
		userID, active, month, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	incomes, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (entity.Income, error) {
		var i entity.Income
		return i, row.Scan(&i.ID, &i.Name)
	})
	if err != nil {
		return nil, 0, err
	}
	if err := loadSchedules(ctx, r.pool, incomes); err != nil {
		return nil, 0, err
	}
	return incomes, total, nil
}

// Find returns one Income of a User. See income.Repository.
func (r *IncomeRepository) Find(ctx context.Context, userID, id string) (entity.Income, bool, error) {
	i := entity.Income{ID: id}
	err := r.pool.QueryRow(ctx, "SELECT name FROM incomes WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL", id, userID).Scan(&i.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Income{}, false, nil
	}
	if err != nil {
		return entity.Income{}, false, err
	}
	one := []entity.Income{i}
	if err := loadSchedules(ctx, r.pool, one); err != nil {
		return entity.Income{}, false, err
	}
	return one[0], true, nil
}

// Create inserts an Income. See income.Repository.
func (r *IncomeRepository) Create(ctx context.Context, userID string, i entity.Income) (string, error) {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, "INSERT INTO incomes (user_id, name) VALUES ($1, $2) RETURNING id", userID, i.Name).Scan(&i.ID)
		if err != nil {
			return err
		}
		return insertSchedule(ctx, tx, i)
	})
	if err != nil {
		return "", err
	}
	return i.ID, nil
}

// Change rewrites a User's Income. The row lock makes concurrent changes take turns.
// See income.Repository.
func (r *IncomeRepository) Change(ctx context.Context, userID, id string, change func(*entity.Income)) (entity.Income, bool, error) {
	var changed entity.Income
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		i := entity.Income{ID: id}
		err := tx.QueryRow(ctx,
			"SELECT name FROM incomes WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL FOR UPDATE", id, userID).Scan(&i.Name)
		if err != nil {
			return err
		}
		one := []entity.Income{i}
		if err := loadSchedules(ctx, tx, one); err != nil {
			return err
		}
		i = one[0]
		change(&i)

		_, err = tx.Exec(ctx, "UPDATE incomes SET name = $2, deleted_at = CASE WHEN $3 THEN now() END WHERE id = $1",
			id, i.Name, i.Deleted)
		if err != nil {
			return err
		}
		for _, statement := range []string{
			"DELETE FROM income_periods WHERE income_id = $1",
			"DELETE FROM income_versions WHERE income_id = $1",
		} {
			if _, err := tx.Exec(ctx, statement, id); err != nil {
				return err
			}
		}
		changed = i
		return insertSchedule(ctx, tx, i)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Income{}, false, nil
	}
	if err != nil {
		return entity.Income{}, false, err
	}
	return changed, true, nil
}

// InMonth returns, for each Income Active in m, its period and amount of then. See month.Incomes.
func (r *IncomeRepository) InMonth(ctx context.Context, userID string, m valueobject.Month) ([]*monthcalc.Recurring, error) {
	month, _ := m.Days()
	rows, err := r.pool.Query(ctx, `SELECT p.from_month, p.to_month, v.effective_from, v.amount
		FROM incomes i
		JOIN income_periods p ON p.income_id = i.id AND p.from_month <= $2 AND (p.to_month IS NULL OR p.to_month >= $2)
		CROSS JOIN LATERAL (SELECT effective_from, amount FROM income_versions
			WHERE income_id = i.id AND effective_from <= $2 ORDER BY effective_from DESC LIMIT 1) v
		WHERE i.user_id = $1`, userID, month)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*monthcalc.Recurring, error) {
		var from, effective time.Time
		var to *time.Time
		var amount decimal.Decimal
		if err := row.Scan(&from, &to, &effective, &amount); err != nil {
			return nil, err
		}
		return &monthcalc.Recurring{
			Periods:  []monthcalc.Period{period(from, to)},
			Versions: []monthcalc.Version{{From: monthOf(effective), Satang: money.Satang(amount)}},
		}, nil
	})
}

// loadSchedules fills in the periods and versions of incomes with one query each.
func loadSchedules(ctx context.Context, db querier, incomes []entity.Income) error {
	ids := make([]string, len(incomes))
	byID := make(map[string]*monthcalc.Recurring, len(incomes))
	for n := range incomes {
		ids[n] = incomes[n].ID
		byID[incomes[n].ID] = &incomes[n].Schedule
	}

	rows, err := db.Query(ctx,
		"SELECT income_id, from_month, to_month FROM income_periods WHERE income_id = ANY($1) ORDER BY income_id, from_month", ids)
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

	rows, err = db.Query(ctx,
		"SELECT income_id, effective_from, amount FROM income_versions WHERE income_id = ANY($1) ORDER BY income_id, effective_from", ids)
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

// insertSchedule writes every period and version in one round trip.
func insertSchedule(ctx context.Context, tx pgx.Tx, i entity.Income) error {
	batch := &pgx.Batch{}
	for _, p := range i.Schedule.Periods {
		from, _ := p.From.Days()
		var to *time.Time
		if p.To != nil {
			first, _ := p.To.Days()
			to = &first
		}
		batch.Queue("INSERT INTO income_periods (income_id, from_month, to_month) VALUES ($1, $2, $3)", i.ID, from, to)
	}
	for _, v := range i.Schedule.Versions {
		from, _ := v.From.Days()
		batch.Queue("INSERT INTO income_versions (income_id, effective_from, amount) VALUES ($1, $2, $3)",
			i.ID, from, money.FromSatang(v.Satang))
	}
	return tx.SendBatch(ctx, batch).Close()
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
