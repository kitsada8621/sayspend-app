// Package llm reaches LLM providers over HTTP.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/usecase/llm"
)

const (
	openAIBaseURL = "https://api.openai.com/v1"
	// A local model may have to load first.
	timeout          = 30 * time.Second
	maxResponseBytes = 1 << 20
)

// refuseLinkLocal keeps a chosen address from reaching the metadata service of a cloud host.
// Loopback and private addresses stay open, for local models. It runs on the resolved address.
func refuseLinkLocal(_, address string, _ syscall.RawConn) error {
	host, err := netip.ParseAddrPort(address)
	if err != nil || host.Addr().Unmap().IsLinkLocalUnicast() {
		return errors.New("the address is not allowed")
	}
	return nil
}

// Client speaks the OpenAI chat protocol, which OpenAI and most local servers share.
type Client struct {
	http *http.Client
}

// NewClient returns a Client. Users choose the address, private ones included for local
// models, so it follows no redirect and never passes on what a server answered.
func NewClient() *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{Timeout: timeout, Control: refuseLinkLocal}).DialContext
	return &Client{http: &http.Client{
		Transport:     transport,
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// Check asks the model for a reply. See llm.Client.
func (c *Client) Check(ctx context.Context, endpoint llm.Endpoint) error {
	if endpoint.Provider != entity.ProviderOpenAI && endpoint.Provider != entity.ProviderOpenAICompatible {
		return llm.ErrUnsupported
	}
	baseURL := endpoint.BaseURL
	if baseURL == "" {
		baseURL = openAIBaseURL
	}
	body, err := json.Marshal(map[string]any{
		"model":    endpoint.Model,
		"messages": []map[string]string{{"role": "user", "content": "ping"}},
	})
	if err != nil {
		return fmt.Errorf("encode chat request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return llm.ErrUnreachable
	}
	request.Header.Set("Content-Type", "application/json")
	if endpoint.APIKey != "" {
		request.Header.Set("Authorization", "Bearer "+endpoint.APIKey)
	}

	response, err := c.http.Do(request)
	if err != nil {
		return llm.ErrUnreachable
	}
	defer func() { _ = response.Body.Close() }()
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized, http.StatusForbidden:
		return llm.ErrKeyRefused
	default:
		return llm.ErrFailed
	}
	var reply struct {
		Choices []json.RawMessage `json:"choices"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxResponseBytes)).Decode(&reply); err != nil || len(reply.Choices) == 0 {
		return llm.ErrFailed
	}
	return nil
}
