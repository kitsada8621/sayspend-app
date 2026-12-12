package postgres

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/usecase/user"
)

// UserRepository stores Users.
type UserRepository struct {
	pool *pgxpool.Pool
}

// NewUserRepository returns a repository on pool.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

const selectUser = "SELECT id, email, password_hash, role, status, created_at FROM users "

// FindByEmail expects a lower-case email.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (entity.User, bool, error) {
	return r.find(ctx, selectUser+"WHERE email = $1", email)
}

// FindByID returns the User with id.
func (r *UserRepository) FindByID(ctx context.Context, id string) (entity.User, bool, error) {
	return r.find(ctx, selectUser+"WHERE id = $1", id)
}

// CreateIfAbsent inserts user unless its email is taken.
func (r *UserRepository) CreateIfAbsent(ctx context.Context, user entity.User) (entity.User, bool, error) {
	err := r.pool.QueryRow(ctx,
		"INSERT INTO users (email, password_hash, role, status) VALUES ($1, $2, $3, $4) ON CONFLICT (email) DO NOTHING RETURNING id, created_at",
		user.Email, user.PasswordHash, user.Role, user.Status).Scan(&user.ID, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.User{}, false, nil
	}
	if err != nil {
		return entity.User{}, false, err
	}
	return user, true, nil
}

// ChangePassword updates the hash and replaces the User's tokens. See auth.UserRepository.
// Updating the User first locks the row, which holds back token rotations until it is done.
func (r *UserRepository) ChangePassword(ctx context.Context, userID, oldHash, newHash string, session entity.RefreshToken) (bool, error) {
	var changed bool
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "UPDATE users SET password_hash = $3 WHERE id = $1 AND password_hash = $2 AND status = 'active'", userID, oldHash, newHash)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		changed = true
		if _, err := tx.Exec(ctx, "DELETE FROM refresh_tokens WHERE user_id = $1", userID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, insertRefreshToken, session.Hash, userID, session.FamilyID, session.ExpiresAt)
		return err
	})
	if err != nil {
		return false, err
	}
	return changed, nil
}

func (r *UserRepository) find(ctx context.Context, query, argument string) (entity.User, bool, error) {
	return scanUser(r.pool.QueryRow(ctx, query, argument))
}

// scanUser reads a row of selectUser.
func scanUser(row pgx.Row) (entity.User, bool, error) {
	var user entity.User
	err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.Status, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.User{}, false, nil
	}
	if err != nil {
		return entity.User{}, false, err
	}
	return user, true, nil
}

// accountColumns are what an Admin sees of a User: the password hash is not read.
const accountColumns = "id, email, role, status, created_at"

func scanAccount(row pgx.CollectableRow) (entity.User, error) {
	var account entity.User
	err := row.Scan(&account.ID, &account.Email, &account.Role, &account.Status, &account.CreatedAt)
	return account, err
}

// List returns a page of Users from the oldest. See user.Repository.
func (r *UserRepository) List(ctx context.Context, status entity.Status, offset, limit int) ([]entity.User, int, error) {
	const filter = "WHERE ($1 = '' OR status = $1) "
	var total int
	if err := r.pool.QueryRow(ctx, "SELECT count(*) FROM users "+filter, status).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx,
		"SELECT "+accountColumns+" FROM users "+filter+"ORDER BY created_at, id LIMIT $2 OFFSET $3",
		status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	users, err := pgx.CollectRows(rows, scanAccount)
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// SetStatus changes the status of a User and, on deactivation, drops their sessions. See user.Repository.
func (r *UserRepository) SetStatus(ctx context.Context, actorID, targetID string, status entity.Status) (entity.User, bool, error) {
	var changed entity.User
	var found bool
	err := r.asAdmin(ctx, actorID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, "UPDATE users SET status = $2 WHERE id = $1 RETURNING "+accountColumns, targetID, status)
		if err != nil {
			return err
		}
		changed, err = pgx.CollectExactlyOneRow(rows, scanAccount)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		found = err == nil
		if err != nil || status != entity.StatusDeactivated {
			return err
		}
		_, err = tx.Exec(ctx, "DELETE FROM refresh_tokens WHERE user_id = $1", targetID)
		return err
	})
	if err != nil {
		return entity.User{}, false, err
	}
	return changed, found, nil
}

// Delete removes a User. Every table that refers to users cascades. See user.Repository.
func (r *UserRepository) Delete(ctx context.Context, actorID, targetID string) (bool, error) {
	var found bool
	err := r.asAdmin(ctx, actorID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "DELETE FROM users WHERE id = $1", targetID)
		found = tag.RowsAffected() == 1
		return err
	})
	if err != nil {
		return false, err
	}
	return found, nil
}

// asAdmin runs change in a transaction while actorID is an active Admin. It locks every
// active Admin, so two of them cannot remove each other at the same moment.
func (r *UserRepository) asAdmin(ctx context.Context, actorID string, change func(tx pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			"SELECT id FROM users WHERE role = 'admin' AND status = 'active' ORDER BY id FOR UPDATE")
		if err != nil {
			return err
		}
		admins, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		if !slices.Contains(admins, actorID) {
			return user.ErrActorNotAdmin
		}
		return change(tx)
	})
}
