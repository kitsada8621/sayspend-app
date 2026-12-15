package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// LLMSettingsRepository stores the LLM settings of each User.
type LLMSettingsRepository struct {
	pool *pgxpool.Pool
}

// NewLLMSettingsRepository returns a repository of LLM settings on pool.
func NewLLMSettingsRepository(pool *pgxpool.Pool) *LLMSettingsRepository {
	return &LLMSettingsRepository{pool: pool}
}

// Find returns a User's settings. See llm.Repository.
func (r *LLMSettingsRepository) Find(ctx context.Context, userID string) (entity.LLMSettings, bool, error) {
	var s entity.LLMSettings
	err := r.pool.QueryRow(ctx,
		"SELECT provider, coalesce(base_url, ''), model, encrypted_api_key FROM llm_settings WHERE user_id = $1", userID).
		Scan(&s.Provider, &s.BaseURL, &s.Model, &s.EncryptedAPIKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.LLMSettings{}, false, nil
	}
	if err != nil {
		return entity.LLMSettings{}, false, err
	}
	return s, true, nil
}

// Save replaces a User's settings. See llm.Repository.
func (r *LLMSettingsRepository) Save(ctx context.Context, userID string, s entity.LLMSettings) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO llm_settings AS old (user_id, provider, base_url, model, encrypted_api_key)
		VALUES ($1, $2, nullif($3, ''), $4, $5)
		ON CONFLICT (user_id) DO UPDATE SET
			provider = excluded.provider, base_url = excluded.base_url, model = excluded.model,
			encrypted_api_key = coalesce(excluded.encrypted_api_key, CASE
				WHEN old.provider = excluded.provider AND old.base_url IS NOT DISTINCT FROM excluded.base_url
				THEN old.encrypted_api_key END)`,
		userID, s.Provider, s.BaseURL, s.Model, s.EncryptedAPIKey)
	return err
}

// DeleteAPIKey removes a User's stored key. See llm.Repository.
func (r *LLMSettingsRepository) DeleteAPIKey(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, "UPDATE llm_settings SET encrypted_api_key = NULL WHERE user_id = $1", userID)
	return err
}
