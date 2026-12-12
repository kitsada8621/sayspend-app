package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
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
	if err := loadIncomeSchedules(ctx, r.pool, incomes); err != nil {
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
	if err := loadIncomeSchedules(ctx, r.pool, one); err != nil {
		return entity.Income{}, false, err
	}
	return one[0], true, nil
}

// InMonths returns, for each Month, the period and amount of then of the Incomes Active in
// it. See month.Incomes.
func (r *IncomeRepository) InMonths(ctx context.Context, userID string,
	months []valueobject.Month) (map[valueobject.Month][]*monthcalc.Recurring, error) {
	return incomeSchedules.inMonths(ctx, r.pool, userID, months)
}

// Create inserts an Income. See income.Repository.
func (r *IncomeRepository) Create(ctx context.Context, userID string, i entity.Income) (string, error) {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, "INSERT INTO incomes (user_id, name) VALUES ($1, $2) RETURNING id", userID, i.Name).Scan(&i.ID)
		if err != nil {
			return err
		}
		return incomeSchedules.insert(ctx, tx, i.ID, i.Schedule)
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
		if err := loadIncomeSchedules(ctx, tx, one); err != nil {
			return err
		}
		i = one[0]
		change(&i)

		_, err = tx.Exec(ctx, "UPDATE incomes SET name = $2, deleted_at = CASE WHEN $3 THEN now() END WHERE id = $1",
			id, i.Name, i.Deleted)
		if err != nil {
			return err
		}
		changed = i
		return incomeSchedules.replace(ctx, tx, id, i.Schedule)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Income{}, false, nil
	}
	if err != nil {
		return entity.Income{}, false, err
	}
	return changed, true, nil
}

func loadIncomeSchedules(ctx context.Context, db querier, incomes []entity.Income) error {
	byID := make(map[string]*monthcalc.Recurring, len(incomes))
	for n := range incomes {
		byID[incomes[n].ID] = &incomes[n].Schedule
	}
	return incomeSchedules.load(ctx, db, byID)
}
