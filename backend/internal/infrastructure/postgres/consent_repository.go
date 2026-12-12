package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// ConsentRepository stores Consents.
type ConsentRepository struct {
	pool *pgxpool.Pool
}

// NewConsentRepository returns a repository of Consents on pool.
func NewConsentRepository(pool *pgxpool.Pool) *ConsentRepository {
	return &ConsentRepository{pool: pool}
}

// Latest returns the newest Consent of a version. See consent.Repository.
func (r *ConsentRepository) Latest(ctx context.Context, userID, version string) (entity.Consent, bool, error) {
	consent := entity.Consent{Version: version}
	// A row in force has no withdrawn_at and comes first.
	err := r.pool.QueryRow(ctx, `SELECT accepted_at, withdrawn_at FROM consents
		WHERE user_id = $1 AND version = $2 ORDER BY withdrawn_at DESC NULLS FIRST LIMIT 1`,
		userID, version).Scan(&consent.AcceptedAt, &consent.WithdrawnAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Consent{}, false, nil
	}
	if err != nil {
		return entity.Consent{}, false, err
	}
	return consent, true, nil
}

// Accept records an acceptance. See consent.Repository.
func (r *ConsentRepository) Accept(ctx context.Context, userID, version string, at time.Time) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO consents (user_id, version, accepted_at) VALUES ($1, $2, $3)
		ON CONFLICT (user_id, version) WHERE withdrawn_at IS NULL DO NOTHING`, userID, version, at)
	return err
}

// Withdraw marks the Consents in force. See consent.Repository.
func (r *ConsentRepository) Withdraw(ctx context.Context, userID string, at time.Time) error {
	_, err := r.pool.Exec(ctx, "UPDATE consents SET withdrawn_at = $2 WHERE user_id = $1 AND withdrawn_at IS NULL", userID, at)
	return err
}
