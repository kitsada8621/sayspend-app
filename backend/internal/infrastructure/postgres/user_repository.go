package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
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
func (r *UserRepository) CreateIfAbsent(ctx context.Context, user entity.User) (bool, error) {
	tag, err := r.pool.Exec(ctx,
		"INSERT INTO users (email, password_hash, role, status) VALUES ($1, $2, $3, $4) ON CONFLICT (email) DO NOTHING",
		user.Email, user.PasswordHash, user.Role, user.Status)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// ChangePassword updates the hash and replaces the User's tokens. See auth.UserRepository.
// Updating the User first locks the row, which holds back token rotations until it is done.
func (r *UserRepository) ChangePassword(ctx context.Context, userID, oldHash, newHash string, session entity.RefreshToken) (bool, error) {
	var changed bool
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "UPDATE users SET password_hash = $3 WHERE id = $1 AND password_hash = $2", userID, oldHash, newHash)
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
