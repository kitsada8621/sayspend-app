package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/monthcalc"
)

// FixedCostRepository stores Fixed Costs with their periods and amount versions.
type FixedCostRepository struct {
	pool *pgxpool.Pool
}

// NewFixedCostRepository returns a repository of Fixed Costs on pool.
func NewFixedCostRepository(pool *pgxpool.Pool) *FixedCostRepository {
	return &FixedCostRepository{pool: pool}
}

// List returns a page of a User's Fixed Costs. See fixedcost.Repository.
func (r *FixedCostRepository) List(ctx context.Context, userID string, active *bool, offset, limit int) ([]entity.FixedCost, int, error) {
	// Switched on is having an open period.
	const where = ` FROM fixed_costs o WHERE o.user_id = $1 AND o.deleted_at IS NULL AND ($2::boolean IS NULL OR $2 = EXISTS (
		SELECT 1 FROM fixed_cost_periods p WHERE p.fixed_cost_id = o.id AND p.to_month IS NULL))`

	var total int
	if err := r.pool.QueryRow(ctx, "SELECT count(*)"+where, userID, active).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx, "SELECT o.id, o.name, o.installment_count, (SELECT count(*)"+tickedPaid+")"+where+" ORDER BY o.created_at, o.id LIMIT $3 OFFSET $4",
		userID, active, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	fixedCosts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (entity.FixedCost, error) {
		var f entity.FixedCost
		return f, row.Scan(&f.ID, &f.Name, &f.InstallmentCount, &f.PaidMonths)
	})
	if err != nil {
		return nil, 0, err
	}
	if err := loadFixedCostSchedules(ctx, r.pool, fixedCosts); err != nil {
		return nil, 0, err
	}
	return fixedCosts, total, nil
}

// Find returns one Fixed Cost of a User. See fixedcost.Repository.
func (r *FixedCostRepository) Find(ctx context.Context, userID, id string) (entity.FixedCost, bool, error) {
	f := entity.FixedCost{ID: id}
	err := r.pool.QueryRow(ctx, "SELECT name, installment_count, (SELECT count(*)"+tickedPaid+") FROM fixed_costs o WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL",
		id, userID).Scan(&f.Name, &f.InstallmentCount, &f.PaidMonths)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.FixedCost{}, false, nil
	}
	if err != nil {
		return entity.FixedCost{}, false, err
	}
	one := []entity.FixedCost{f}
	if err := loadFixedCostSchedules(ctx, r.pool, one); err != nil {
		return entity.FixedCost{}, false, err
	}
	return one[0], true, nil
}

// Create inserts a Fixed Cost. See fixedcost.Repository.
func (r *FixedCostRepository) Create(ctx context.Context, userID string, f entity.FixedCost) (string, error) {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, "INSERT INTO fixed_costs (user_id, name, installment_count) VALUES ($1, $2, $3) RETURNING id",
			userID, f.Name, f.InstallmentCount).Scan(&f.ID)
		if err != nil {
			return err
		}
		return fixedCostSchedules.insert(ctx, tx, f.ID, f.Schedule)
	})
	if err != nil {
		return "", err
	}
	return f.ID, nil
}

// Change rewrites a User's Fixed Cost. The row lock makes concurrent changes take turns.
// See fixedcost.Repository.
func (r *FixedCostRepository) Change(ctx context.Context, userID, id string, change func(*entity.FixedCost)) (entity.FixedCost, bool, error) {
	var changed entity.FixedCost
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		f := entity.FixedCost{ID: id}
		err := tx.QueryRow(ctx,
			"SELECT name, installment_count FROM fixed_costs WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL FOR UPDATE",
			id, userID).Scan(&f.Name, &f.InstallmentCount)
		if err != nil {
			return err
		}
		one := []entity.FixedCost{f}
		if err := loadFixedCostSchedules(ctx, tx, one); err != nil {
			return err
		}
		f = one[0]
		change(&f)

		_, err = tx.Exec(ctx, "UPDATE fixed_costs SET name = $2, installment_count = $3, deleted_at = CASE WHEN $4 THEN now() END WHERE id = $1",
			id, f.Name, f.InstallmentCount, f.Deleted)
		if err != nil {
			return err
		}
		if err := fixedCostSchedules.replace(ctx, tx, id, f.Schedule); err != nil {
			return err
		}
		// Counted after the periods changed, since only a tick inside one counts.
		err = tx.QueryRow(ctx, "SELECT (SELECT count(*)"+tickedPaid+") FROM fixed_costs o WHERE id = $1 AND user_id = $2", id, userID).Scan(&f.PaidMonths)
		changed = f
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.FixedCost{}, false, nil
	}
	if err != nil {
		return entity.FixedCost{}, false, err
	}
	return changed, true, nil
}

func loadFixedCostSchedules(ctx context.Context, db querier, fixedCosts []entity.FixedCost) error {
	byID := make(map[string]*monthcalc.Recurring, len(fixedCosts))
	for n := range fixedCosts {
		byID[fixedCosts[n].ID] = &fixedCosts[n].Schedule
	}
	return fixedCostSchedules.load(ctx, db, byID)
}
