package llm

import (
	"context"
	"errors"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// Endpoint is one model on one provider, with the key that opens it.
type Endpoint struct {
	Provider entity.LLMProvider
	// BaseURL is empty for the provider's own address.
	BaseURL string
	Model   string
	// APIKey is empty for a server that asks for none.
	APIKey string
}

// Client talks to LLM providers.
type Client interface {
	// Check asks the model for a reply, to prove the Endpoint works. It returns one of the
	// errors below.
	Check(ctx context.Context, endpoint Endpoint) error
}

// Why a provider could not be used. None of them carries what the provider answered.
var (
	ErrUnsupported = errors.New("the provider has no adapter")
	ErrUnreachable = errors.New("the provider cannot be reached")
	ErrKeyRefused  = errors.New("the provider refused the api key")
	ErrFailed      = errors.New("the provider did not complete the request")
)
