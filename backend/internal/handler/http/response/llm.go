package response

import (
	"time"

	"github.com/kitsada8621/sayspend-app/internal/usecase/consent"
	"github.com/kitsada8621/sayspend-app/internal/usecase/llm"
)

// LLMSettings is a User's LLM settings as the API shows them.
type LLMSettings struct {
	Provider     string `json:"provider"`
	BaseURL      string `json:"baseUrl,omitempty"`
	Model        string `json:"model"`
	HasAPIKey    bool   `json:"hasApiKey"`
	APIKeyMasked string `json:"apiKeyMasked,omitempty"`
}

// NewLLMSettings maps settings to their DTO.
func NewLLMSettings(s llm.Settings) LLMSettings {
	return LLMSettings{
		Provider: string(s.Provider), BaseURL: s.BaseURL, Model: s.Model,
		HasAPIKey: s.APIKeyMasked != "", APIKeyMasked: s.APIKeyMasked,
	}
}

// Consent is a User's Consent as the API shows it.
type Consent struct {
	CurrentVersion string     `json:"currentVersion"`
	Accepted       bool       `json:"accepted"`
	AcceptedAt     *time.Time `json:"acceptedAt,omitempty"`
	WithdrawnAt    *time.Time `json:"withdrawnAt,omitempty"`
}

// NewConsent maps a Consent state to its DTO.
func NewConsent(s consent.State) Consent {
	return Consent{CurrentVersion: s.CurrentVersion, Accepted: s.Accepted, AcceptedAt: s.AcceptedAt, WithdrawnAt: s.WithdrawnAt}
}
