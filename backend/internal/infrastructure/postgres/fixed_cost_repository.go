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
	pool querier
}

// NewFixedCostRepository returns a repository of Fixed Costs on pool.
func NewFixedCostRepository(pool *pgxpool.Pool) *FixedCostRepository {
	return &FixedCostRepository{pool: pool}
}

// List returns a page of a User's Fixed Costs. See fixedcost.Repository.
func (r *FixedCostRepository) List(ctx context.Context, userID string, active *bool, offset, limit int) ([]entity.FixedCost, int, error) {
	// Switched on is having an open period.
	const where = ` WHERE o.user_id = $1 AND o.deleted_at IS NULL AND ($2::boolean IS NULL OR $2 = EXISTS (
		SELECT 1 FROM fixed_cost_periods p WHERE p.fixed_cost_id = o.id AND p.to_month IS NULL))`

	var total int
	if err := r.pool.QueryRow(ctx, "SELECT count(*) FROM fixed_costs o"+where, userID, active).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx, "SELECT o.id, o.name, o.installment_count, (SELECT count(*)"+paidMonths+"), c.id, c.name, p.id, p.name"+fromLabeled+where+" ORDER BY o.created_at, o.id LIMIT $3 OFFSET $4",
		userID, active, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	fixedCosts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (entity.FixedCost, error) {
		var f entity.FixedCost
		var categoryID, categoryName, methodID, methodName *string
		err := row.Scan(&f.ID, &f.Name, &f.InstallmentCount, &f.PaidMonths, &categoryID, &categoryName, &methodID, &methodName)
		f.Category, f.PaymentMethod = labelOf(categoryID, categoryName), labelOf(methodID, methodName)
		return f, err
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
	var categoryID, categoryName, methodID, methodName *string
	err := r.pool.QueryRow(ctx, "SELECT o.name, o.installment_count, (SELECT count(*)"+paidMonths+"), c.id, c.name, p.id, p.name"+fromLabeled+
		" WHERE o.id = $1 AND o.user_id = $2 AND o.deleted_at IS NULL",
		id, userID).Scan(&f.Name, &f.InstallmentCount, &f.PaidMonths, &categoryID, &categoryName, &methodID, &methodName)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.FixedCost{}, false, nil
	}
	if err != nil {
		return entity.FixedCost{}, false, err
	}
	f.Category, f.PaymentMethod = labelOf(categoryID, categoryName), labelOf(methodID, methodName)
	one := []entity.FixedCost{f}
	if err := loadFixedCostSchedules(ctx, r.pool, one); err != nil {
		return entity.FixedCost{}, false, err
	}
	return one[0], true, nil
}

// Create inserts a Fixed Cost. See fixedcost.Repository.
func (r *FixedCostRepository) Create(ctx context.Context, userID string, f entity.FixedCost) (string, error) {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `INSERT INTO fixed_costs (user_id, name, installment_count, category_id, payment_method_id)
			VALUES ($1, $2, $3, nullif($4, '')::uuid, nullif($5, '')::uuid) RETURNING id`,
			userID, f.Name, f.InstallmentCount, labelID(f.Category), labelID(f.PaymentMethod)).Scan(&f.ID)
		if err != nil {
			return labelError(err)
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
		var categoryID, categoryName, methodID, methodName *string
		err := tx.QueryRow(ctx,
			"SELECT o.name, o.installment_count, c.id, c.name, p.id, p.name"+fromLabeled+
				" WHERE o.id = $1 AND o.user_id = $2 AND o.deleted_at IS NULL FOR UPDATE OF o",
			id, userID).Scan(&f.Name, &f.InstallmentCount, &categoryID, &categoryName, &methodID, &methodName)
		if err != nil {
			return err
		}
		f.Category, f.PaymentMethod = labelOf(categoryID, categoryName), labelOf(methodID, methodName)
		one := []entity.FixedCost{f}
		if err := loadFixedCostSchedules(ctx, tx, one); err != nil {
			return err
		}
		f = one[0]
		before := f
		change(&f)

		// A label column is written only when it changed, so that a change of something else
		// never contends with a concurrent delete of the label.
		_, err = tx.Exec(ctx, `UPDATE fixed_costs SET name = $2, installment_count = $3, deleted_at = CASE WHEN $4 THEN now() END,
			category_id = CASE WHEN $5 THEN nullif($6, '')::uuid ELSE category_id END,
			payment_method_id = CASE WHEN $7 THEN nullif($8, '')::uuid ELSE payment_method_id END WHERE id = $1`,
			id, f.Name, f.InstallmentCount, f.Deleted,
			labelID(before.Category) != labelID(f.Category), labelID(f.Category),
			labelID(before.PaymentMethod) != labelID(f.PaymentMethod), labelID(f.PaymentMethod))
		if err != nil {
			return labelError(err)
		}
		if err := fixedCostSchedules.replace(ctx, tx, id, f.Schedule); err != nil {
			return err
		}
		// The names of the labels, as stored now.
		err = tx.QueryRow(ctx, "SELECT c.id, c.name, p.id, p.name"+fromLabeled+" WHERE o.id = $1", id).
			Scan(&categoryID, &categoryName, &methodID, &methodName)
		if err != nil {
			return err
		}
		f.Category, f.PaymentMethod = labelOf(categoryID, categoryName), labelOf(methodID, methodName)
		// Counted after the periods changed, since only an Expense inside one counts.
		err = tx.QueryRow(ctx, "SELECT (SELECT count(*)"+paidMonths+") FROM fixed_costs o WHERE id = $1 AND user_id = $2", id, userID).Scan(&f.PaidMonths)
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

// fromLabeled reads a Fixed Cost o with the names of its labels.
const fromLabeled = ` FROM fixed_costs o
	LEFT JOIN categories c ON c.id = o.category_id
	LEFT JOIN payment_methods p ON p.id = o.payment_method_id`

func loadFixedCostSchedules(ctx context.Context, db querier, fixedCosts []entity.FixedCost) error {
	byID := make(map[string]*monthcalc.Recurring, len(fixedCosts))
	for n := range fixedCosts {
		byID[fixedCosts[n].ID] = &fixedCosts[n].Schedule
	}
	return fixedCostSchedules.load(ctx, db, byID)
}
