package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

const uniqueViolation = "23505"

// LabelRepository stores the Labels of one table.
type LabelRepository struct {
	pool querier
	// table is one of the constants below, never input, so it is safe in a statement.
	table string
}

// NewCategoryRepository returns a repository of Categories on pool.
func NewCategoryRepository(pool *pgxpool.Pool) *LabelRepository {
	return &LabelRepository{pool: pool, table: "categories"}
}

// NewPaymentMethodRepository returns a repository of Payment Methods on pool.
func NewPaymentMethodRepository(pool *pgxpool.Pool) *LabelRepository {
	return &LabelRepository{pool: pool, table: "payment_methods"}
}

// List returns a page of a User's Labels by name. See label.Repository.
func (r *LabelRepository) List(ctx context.Context, userID string, offset, limit int) ([]entity.Label, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, "SELECT count(*) FROM "+r.table+" WHERE user_id = $1", userID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx,
		"SELECT id, name FROM "+r.table+" WHERE user_id = $1 ORDER BY lower(name) LIMIT $2 OFFSET $3",
		userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	labels, err := pgx.CollectRows(rows, pgx.RowToStructByPos[entity.Label])
	if err != nil {
		return nil, 0, err
	}
	return labels, total, nil
}

// FindByName returns a User's Label of a name. See label.Repository.
func (r *LabelRepository) FindByName(ctx context.Context, userID, name string) (entity.Label, bool, error) {
	var found entity.Label
	// lower() on both sides, as the unique index on the name has it.
	err := r.pool.QueryRow(ctx, "SELECT id, name FROM "+r.table+" WHERE user_id = $1 AND lower(name) = lower($2)",
		userID, name).Scan(&found.ID, &found.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Label{}, false, nil
	}
	return found, err == nil, err
}

// Create inserts a Label. See label.Repository.
func (r *LabelRepository) Create(ctx context.Context, userID, name string) (entity.Label, error) {
	created := entity.Label{Name: name}
	err := r.pool.QueryRow(ctx, "INSERT INTO "+r.table+" (user_id, name) VALUES ($1, $2) RETURNING id", userID, name).Scan(&created.ID)
	if err != nil {
		return entity.Label{}, nameError(err)
	}
	return created, nil
}

// Rename changes the name of a User's Label. See label.Repository.
func (r *LabelRepository) Rename(ctx context.Context, userID, id, name string) (bool, error) {
	tag, err := r.pool.Exec(ctx, "UPDATE "+r.table+" SET name = $3 WHERE id = $1 AND user_id = $2", id, userID, name)
	if err != nil {
		return false, nameError(err)
	}
	return tag.RowsAffected() == 1, nil
}

// Delete removes a User's Label. See label.Repository.
func (r *LabelRepository) Delete(ctx context.Context, userID, id string) (bool, error) {
	tag, err := r.pool.Exec(ctx, "DELETE FROM "+r.table+" WHERE id = $1 AND user_id = $2", id, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// The unique index on the name is the only one an insert or a rename can break.
func nameError(err error) error {
	var failure *pgconn.PgError
	if errors.As(err, &failure) && failure.Code == uniqueViolation {
		return domain.ErrNameTaken
	}
	return err
}

// labelOf is the label of a left-joined id and name, or nil when the row has none.
func labelOf(id, name *string) *entity.Label {
	if id == nil {
		return nil
	}
	return &entity.Label{ID: *id, Name: *name}
}

// labelID is the id to store for a label, empty for none.
func labelID(l *entity.Label) string {
	if l == nil {
		return ""
	}
	return l.ID
}
