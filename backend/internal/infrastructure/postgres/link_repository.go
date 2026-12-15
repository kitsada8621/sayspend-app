package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// LinkRepository stores hashed one-time links.
type LinkRepository struct {
	pool *pgxpool.Pool
}

// NewLinkRepository returns a repository on pool.
func NewLinkRepository(pool *pgxpool.Pool) *LinkRepository {
	return &LinkRepository{pool: pool}
}

const deleteUnusedLinks = "DELETE FROM one_time_links WHERE user_id = $1 AND used_at IS NULL"

// replaceLink invalidates the unused links of the same purpose and stores link.
func replaceLink(ctx context.Context, tx pgx.Tx, userID string, link entity.OneTimeLink) error {
	if _, err := tx.Exec(ctx, deleteUnusedLinks+" AND purpose = $2", userID, link.Purpose); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, "INSERT INTO one_time_links (token_hash, user_id, purpose, expires_at) VALUES ($1, $2, $3, $4)",
		link.Hash, userID, link.Purpose, link.ExpiresAt)
	return err
}

// Invite stores an invited User and their Invitation. See link.Repository.
func (r *LinkRepository) Invite(ctx context.Context, actorID string, invited entity.User, invitation entity.OneTimeLink) (string, bool, error) {
	var id string
	var ok bool
	err := asAdmin(ctx, r.pool, actorID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			"INSERT INTO users (email, password_hash, role, status) VALUES ($1, $2, $3, $4) ON CONFLICT (email) DO NOTHING",
			invited.Email, invited.PasswordHash, invited.Role, invited.Status)
		if err != nil {
			return err
		}
		// The lock holds back an acceptance of the older Invitation until this one is stored.
		var status entity.Status
		if err := tx.QueryRow(ctx, "SELECT id, status FROM users WHERE email = $1 FOR UPDATE", invited.Email).Scan(&id, &status); err != nil {
			return err
		}
		if status != entity.StatusInvited {
			return nil
		}
		ok = true
		return replaceLink(ctx, tx, id, invitation)
	})
	if err != nil {
		return "", false, err
	}
	return id, ok, nil
}

// IssueReset stores a Reset Link for an active User. See link.Repository.
func (r *LinkRepository) IssueReset(ctx context.Context, actorID string, reset entity.OneTimeLink) (entity.User, bool, error) {
	var user entity.User
	var found bool
	err := asAdmin(ctx, r.pool, actorID, func(tx pgx.Tx) error {
		var err error
		user, found, err = lockAccount(ctx, tx, reset.UserID)
		if err != nil || !found || user.Status != entity.StatusActive {
			return err
		}
		return replaceLink(ctx, tx, user.ID, reset)
	})
	if err != nil {
		return entity.User{}, false, err
	}
	return user, found, nil
}

// Find returns the link with hash and its User.
func (r *LinkRepository) Find(ctx context.Context, hash []byte) (entity.OneTimeLink, entity.User, bool, error) {
	link := entity.OneTimeLink{Hash: hash}
	var user entity.User
	var usedAt *time.Time
	err := r.pool.QueryRow(ctx,
		`SELECT l.user_id, l.purpose, l.expires_at, l.used_at, u.email, u.status
		FROM one_time_links l JOIN users u ON u.id = l.user_id WHERE l.token_hash = $1`, hash).
		Scan(&link.UserID, &link.Purpose, &link.ExpiresAt, &usedAt, &user.Email, &user.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.OneTimeLink{}, entity.User{}, false, nil
	}
	if err != nil {
		return entity.OneTimeLink{}, entity.User{}, false, err
	}
	if usedAt != nil {
		link.UsedAt = *usedAt
	}
	user.ID = link.UserID
	return link, user, true, nil
}

// errNotUsable rolls a consumption back.
var errNotUsable = errors.New("the link is not usable")

// Consume uses a link to set a password. See link.Repository.
func (r *LinkRepository) Consume(ctx context.Context, hash []byte, passwordHash string, now time.Time) (string, bool, error) {
	var userID string
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// The User is locked before the link, the order in which an Admin replaces one.
		err := tx.QueryRow(ctx,
			"SELECT id FROM users WHERE id = (SELECT user_id FROM one_time_links WHERE token_hash = $1) FOR UPDATE", hash).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNotUsable
		}
		if err != nil {
			return err
		}
		var purpose entity.LinkPurpose
		err = tx.QueryRow(ctx,
			"UPDATE one_time_links SET used_at = $2 WHERE token_hash = $1 AND used_at IS NULL AND expires_at > $2 RETURNING purpose",
			hash, now).Scan(&purpose)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNotUsable
		}
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, "UPDATE users SET password_hash = $2, status = 'active' WHERE id = $1 AND status = $3",
			userID, passwordHash, purpose.RequiredStatus())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errNotUsable
		}
		_, err = tx.Exec(ctx, "DELETE FROM refresh_tokens WHERE user_id = $1", userID)
		return err
	})
	if errors.Is(err, errNotUsable) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return userID, true, nil
}
