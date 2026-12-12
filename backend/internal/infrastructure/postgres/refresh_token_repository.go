package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/usecase/auth"
)

// RefreshTokenRepository stores hashed refresh tokens.
type RefreshTokenRepository struct {
	pool *pgxpool.Pool
}

// NewRefreshTokenRepository returns a repository on pool.
func NewRefreshTokenRepository(pool *pgxpool.Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{pool: pool}
}

const insertRefreshToken = "INSERT INTO refresh_tokens (token_hash, user_id, family_id, expires_at) VALUES ($1, $2, $3, $4)"

const deleteExpiredTokens = "DELETE FROM refresh_tokens WHERE user_id = $1 AND expires_at <= $2"

// Create stores token and drops the User's expired ones.
func (r *RefreshTokenRepository) Create(ctx context.Context, token entity.RefreshToken, now time.Time) error {
	if _, err := r.pool.Exec(ctx, deleteExpiredTokens, token.UserID, now); err != nil {
		return err
	}
	_, err := r.pool.Exec(ctx, insertRefreshToken, token.Hash, token.UserID, token.FamilyID, token.ExpiresAt)
	return err
}

// Rotate replaces a usable token with next. See auth.TokenRepository.
func (r *RefreshTokenRepository) Rotate(ctx context.Context, oldHash []byte, next entity.RefreshToken, now time.Time) (entity.User, bool, error) {
	var user entity.User
	var ok, reused bool
	err := r.inFamily(ctx, oldHash, func(tx pgx.Tx, familyID string) error {
		err := tx.QueryRow(ctx,
			"UPDATE refresh_tokens SET revoked_at = $2 WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > $2 RETURNING user_id",
			oldHash, now).Scan(&user.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			var revoked bool
			err = tx.QueryRow(ctx, "SELECT revoked_at IS NOT NULL, user_id FROM refresh_tokens WHERE token_hash = $1", oldHash).Scan(&revoked, &user.ID)
			if err != nil || !revoked {
				return err
			}
			reused = true
			return revokeFamily(ctx, tx, familyID, now)
		}
		if err != nil {
			return err
		}
		ok = true
		// Read the User here, so that a failure rolls the rotation back.
		user, _, err = scanUser(tx.QueryRow(ctx, selectUser+"WHERE id = $1", user.ID))
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, deleteExpiredTokens, user.ID, now); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, insertRefreshToken, next.Hash, user.ID, familyID, next.ExpiresAt)
		return err
	})
	if err != nil {
		return entity.User{}, false, err
	}
	if reused {
		return entity.User{}, false, &auth.TokenReusedError{UserID: user.ID}
	}
	return user, ok, nil
}

// Revoke ends the family of the token when it belongs to userID.
func (r *RefreshTokenRepository) Revoke(ctx context.Context, hash []byte, userID string, now time.Time) error {
	return r.inFamily(ctx, hash, func(tx pgx.Tx, familyID string) error {
		var owned bool
		err := tx.QueryRow(ctx, "SELECT user_id = $2 FROM refresh_tokens WHERE token_hash = $1", hash, userID).Scan(&owned)
		if err != nil || !owned {
			return err
		}
		return revokeFamily(ctx, tx, familyID, now)
	})
}

// inFamily runs change in a transaction that holds the lock of the token's family, so a
// token being rotated cannot escape a revocation. An unknown token runs nothing.
func (r *RefreshTokenRepository) inFamily(ctx context.Context, hash []byte, change func(tx pgx.Tx, familyID string) error) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var familyID string
		err := tx.QueryRow(ctx, "SELECT family_id FROM refresh_tokens WHERE token_hash = $1", hash).Scan(&familyID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", familyID); err != nil {
			return err
		}
		return change(tx, familyID)
	})
}

func revokeFamily(ctx context.Context, tx pgx.Tx, familyID string, now time.Time) error {
	_, err := tx.Exec(ctx, "UPDATE refresh_tokens SET revoked_at = $2 WHERE family_id = $1 AND revoked_at IS NULL", familyID, now)
	return err
}
