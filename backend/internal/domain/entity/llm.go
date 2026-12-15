package entity

import "time"

// LLMProvider is the company or protocol an LLM is reached through.
type LLMProvider string

// The providers a User can choose.
const (
	ProviderOpenAI           LLMProvider = "openai"
	ProviderAnthropic        LLMProvider = "anthropic"
	ProviderGemini           LLMProvider = "gemini"
	ProviderOpenAICompatible LLMProvider = "openaiCompatible"
)

// The API contract's limits, in characters.
const (
	MaxLLMModelLength   = 100
	MaxLLMBaseURLLength = 500
	MaxLLMAPIKeyLength  = 500
)

// LLMSettings is which LLM a User's chat goes to.
type LLMSettings struct {
	Provider LLMProvider
	// BaseURL is empty for the provider's own address.
	BaseURL string
	Model   string
	// EncryptedAPIKey is nil when no key is stored.
	EncryptedAPIKey []byte
}

// ConsentVersion names the Consent text the web app shows. Raise it when the text changes,
// and every User has to accept again.
const ConsentVersion = "1"

// Consent is one acceptance of a version of the Consent text.
type Consent struct {
	Version     string
	AcceptedAt  time.Time
	WithdrawnAt *time.Time
}
