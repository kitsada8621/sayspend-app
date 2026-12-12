package request

import (
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/usecase/llm"
)

// LLMSettings is the body of PUT /llm-settings and POST /llm-settings/test.
type LLMSettings struct {
	Provider entity.LLMProvider `json:"provider"`
	BaseURL  *string            `json:"baseUrl"`
	Model    string             `json:"model"`
	// APIKey is absent to use the stored one.
	APIKey *string `json:"apiKey"`
}

// Validate returns one error per invalid field.
func (s LLMSettings) Validate() []domain.FieldError {
	var fields []domain.FieldError
	fail := func(field, rule string) {
		if rule != "" {
			fields = append(fields, domain.FieldError{Field: field, Rule: rule})
		}
	}
	switch s.Provider {
	case entity.ProviderOpenAI, entity.ProviderAnthropic, entity.ProviderGemini, entity.ProviderOpenAICompatible:
	case "":
		fail("provider", "required")
	default:
		fail("provider", "invalidValue")
	}
	fail("baseUrl", s.baseURLRule())
	fail("model", textRule(strings.TrimSpace(s.Model), entity.MaxLLMModelLength, unicode.IsControl))
	if s.APIKey != nil {
		// It travels in an HTTP header: printable ASCII without spaces.
		unprintable := func(r rune) bool { return r <= ' ' || r > '~' }
		fail("apiKey", textRule(*s.APIKey, entity.MaxLLMAPIKeyLength, unprintable))
	}
	return fields
}

func (s LLMSettings) baseURLRule() string {
	value := s.baseURL()
	if value == "" {
		if s.Provider == entity.ProviderOpenAICompatible {
			return "required"
		}
		return ""
	}
	if utf8.RuneCountInString(value) > entity.MaxLLMBaseURLLength {
		return "maxLength"
	}
	// Credentials, a query or a fragment could hide a secret in what is stored in the clear.
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" ||
		parsed.User != nil || parsed.RawQuery != "" || parsed.ForceQuery || strings.Contains(value, "#") {
		return "url"
	}
	return ""
}

func (s LLMSettings) baseURL() string {
	if s.BaseURL == nil {
		return ""
	}
	return strings.TrimRight(strings.TrimSpace(*s.BaseURL), "/")
}

// Input is the body as the use case takes it. It is meaningful only after Validate passed.
func (s LLMSettings) Input() llm.Input {
	input := llm.Input{Provider: s.Provider, BaseURL: s.baseURL(), Model: strings.TrimSpace(s.Model)}
	if s.APIKey != nil {
		input.APIKey = *s.APIKey
	}
	return input
}

// AcceptConsent is the body of POST /consent.
type AcceptConsent struct {
	Version string `json:"version"`
}

// Validate returns one error per invalid field.
func (a AcceptConsent) Validate() []domain.FieldError {
	if a.Version == "" {
		return []domain.FieldError{{Field: "version", Rule: "required"}}
	}
	return nil
}
