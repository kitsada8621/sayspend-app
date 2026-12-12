package llm

import (
	"context"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// Repository stores the LLM settings of each User.
type Repository interface {
	// Find reports false when the User has saved none.
	Find(ctx context.Context, userID string) (entity.LLMSettings, bool, error)
	// Save replaces the settings. A nil EncryptedAPIKey keeps the stored key, but only while
	// provider and base URL stay the same; otherwise the key is dropped.
	Save(ctx context.Context, userID string, settings entity.LLMSettings) error
	DeleteAPIKey(ctx context.Context, userID string) error
}
