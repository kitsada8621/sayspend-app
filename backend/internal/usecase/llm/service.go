// Package llm lets a User choose and check the LLM their chat goes to.
package llm

import (
	"context"
	"errors"
	"fmt"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// Consents tells whether a User's data may go to an LLM.
type Consents interface {
	Accepted(ctx context.Context, userID string) (bool, error)
}

// Cipher encrypts API keys. Only the same owner can decrypt what it sealed.
type Cipher interface {
	Encrypt(plain, owner string) ([]byte, error)
	Decrypt(sealed []byte, owner string) (string, error)
}

// Service manages LLM settings. userID is always the authenticated User.
type Service struct {
	settings Repository
	consents Consents
	cipher   Cipher
	client   Client
}

// NewService wires the use case.
func NewService(settings Repository, consents Consents, cipher Cipher, client Client) *Service {
	return &Service{settings: settings, consents: consents, cipher: cipher, client: client}
}

// Input is what a User typed. An empty APIKey means the stored one.
type Input struct {
	Provider entity.LLMProvider
	BaseURL  string
	Model    string
	APIKey   string
}

// Settings is what a User may see of their settings. The key is only ever masked.
type Settings struct {
	Provider entity.LLMProvider
	BaseURL  string
	Model    string
	// APIKeyMasked is empty when no key is stored.
	APIKeyMasked string
}

// Get returns the User's settings, and reports false when none are saved.
func (s *Service) Get(ctx context.Context, userID string) (Settings, bool, error) {
	stored, found, err := s.settings.Find(ctx, userID)
	if err != nil {
		return Settings{}, false, fmt.Errorf("find llm settings: %w", err)
	}
	if !found {
		return Settings{}, false, nil
	}
	settings := Settings{Provider: stored.Provider, BaseURL: stored.BaseURL, Model: stored.Model}
	if stored.EncryptedAPIKey != nil {
		key, err := s.cipher.Decrypt(stored.EncryptedAPIKey, userID)
		if err != nil {
			return Settings{}, false, fmt.Errorf("decrypt api key: %w", err)
		}
		settings.APIKeyMasked = mask(key)
	}
	return settings, true, nil
}

// Save stores the User's settings.
func (s *Service) Save(ctx context.Context, userID string, input Input) (Settings, error) {
	if _, err := s.usableKey(ctx, userID, input); err != nil {
		return Settings{}, err
	}
	stored := entity.LLMSettings{Provider: input.Provider, BaseURL: input.BaseURL, Model: input.Model}
	if input.APIKey != "" {
		sealed, err := s.cipher.Encrypt(input.APIKey, userID)
		if err != nil {
			return Settings{}, fmt.Errorf("encrypt api key: %w", err)
		}
		stored.EncryptedAPIKey = sealed
	}
	if err := s.settings.Save(ctx, userID, stored); err != nil {
		return Settings{}, fmt.Errorf("save llm settings: %w", err)
	}
	saved, _, err := s.Get(ctx, userID)
	return saved, err
}

// Test checks that the model answers, without saving anything.
func (s *Service) Test(ctx context.Context, userID string, input Input) error {
	key, err := s.usableKey(ctx, userID, input)
	if err != nil {
		return err
	}
	err = s.client.Check(ctx, Endpoint{Provider: input.Provider, BaseURL: input.BaseURL, Model: input.Model, APIKey: key})
	var reason string
	switch {
	case errors.Is(err, ErrUnsupported):
		reason = "llm_unsupported"
	case errors.Is(err, ErrUnreachable):
		reason = "llm_unreachable"
	case errors.Is(err, ErrKeyRefused):
		reason = "llm_key_refused"
	case errors.Is(err, ErrFailed):
		reason = "llm_failed"
	default:
		return err
	}
	return &domain.Error{Code: domain.CodeBusinessRule, Reason: reason}
}

// DeleteAPIKey removes the stored key and keeps the rest.
func (s *Service) DeleteAPIKey(ctx context.Context, userID string) error {
	if err := s.settings.DeleteAPIKey(ctx, userID); err != nil {
		return fmt.Errorf("delete api key: %w", err)
	}
	return nil
}

// usableKey checks Consent and returns the key the input stands for. The stored key goes
// only to the provider and base URL it was saved for: otherwise whoever holds an access
// token could have it sent to a server of their own.
func (s *Service) usableKey(ctx context.Context, userID string, input Input) (string, error) {
	accepted, err := s.consents.Accepted(ctx, userID)
	if err != nil {
		return "", err
	}
	if !accepted {
		return "", &domain.Error{Code: domain.CodeBusinessRule, Reason: "consent_required"}
	}
	if input.APIKey != "" {
		return input.APIKey, nil
	}

	stored, _, err := s.settings.Find(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("find llm settings: %w", err)
	}
	if stored.EncryptedAPIKey == nil {
		// Only a self-hosted server may have no key.
		if input.Provider != entity.ProviderOpenAICompatible {
			return "", keyError("required")
		}
		return "", nil
	}
	if stored.Provider != input.Provider || stored.BaseURL != input.BaseURL {
		return "", keyError("reenterKey")
	}
	key, err := s.cipher.Decrypt(stored.EncryptedAPIKey, userID)
	if err != nil {
		return "", fmt.Errorf("decrypt api key: %w", err)
	}
	return key, nil
}

func keyError(rule string) error {
	return &domain.Error{Code: domain.CodeValidation, Fields: []domain.FieldError{{Field: "apiKey", Rule: rule}}}
}

// mask shows enough of a key to tell it apart, such as sk-…a1b2. A short key shows nothing.
func mask(key string) string {
	if len(key) < 12 {
		return "…"
	}
	return key[:3] + "…" + key[len(key)-4:]
}

// ChatEndpoint is the agent gate: it returns where the User's chat goes, or a FORBIDDEN
// error saying what is missing.
func (s *Service) ChatEndpoint(ctx context.Context, userID string) (Endpoint, error) {
	locked := func(reason string) (Endpoint, error) {
		return Endpoint{}, &domain.Error{Code: domain.CodeForbidden, Reason: reason}
	}
	stored, found, err := s.settings.Find(ctx, userID)
	if err != nil {
		return Endpoint{}, fmt.Errorf("find llm settings: %w", err)
	}
	// Only a self-hosted server may have no key.
	if !found || (stored.EncryptedAPIKey == nil && stored.Provider != entity.ProviderOpenAICompatible) {
		return locked("llm_not_configured")
	}
	accepted, err := s.consents.Accepted(ctx, userID)
	if err != nil {
		return Endpoint{}, err
	}
	if !accepted {
		return locked("consent_required")
	}
	if stored.Provider != entity.ProviderOpenAI && stored.Provider != entity.ProviderOpenAICompatible {
		return locked("chat_unsupported")
	}
	endpoint := Endpoint{Provider: stored.Provider, BaseURL: stored.BaseURL, Model: stored.Model}
	if stored.EncryptedAPIKey != nil {
		if endpoint.APIKey, err = s.cipher.Decrypt(stored.EncryptedAPIKey, userID); err != nil {
			return Endpoint{}, fmt.Errorf("decrypt api key: %w", err)
		}
	}
	return endpoint, nil
}
