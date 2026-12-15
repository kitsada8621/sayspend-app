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

// Client reaches a provider with the protocol of that provider.
type Client struct {
	http *http.Client
	// streams has no overall timeout, which would cut a long reply off.
	streams *http.Client
}

// NewClient returns a Client. Users choose the address, private ones included for local
// models, so it follows no redirect and never passes on what a server answered.
func NewClient() *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{Timeout: timeout, Control: refuseLinkLocal}).DialContext
	noRedirect := func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Client{
		http:    &http.Client{Transport: transport, Timeout: timeout, CheckRedirect: noRedirect},
		streams: &http.Client{Transport: transport, CheckRedirect: noRedirect},
	}
}

// Check asks the model for a reply. See llm.Client.
func (c *Client) Check(ctx context.Context, endpoint llm.Endpoint) error {
	switch endpoint.Provider {
	case entity.ProviderAnthropic:
		return c.checkAnthropic(ctx, endpoint)
	case entity.ProviderGemini:
		return c.checkGemini(ctx, endpoint)
	case entity.ProviderOpenAI, entity.ProviderOpenAICompatible:
		return c.checkOpenAI(ctx, endpoint)
	}
	return errNoAdapter(endpoint)
}

// Validation lets no other provider in, so this is a bug when it happens.
func errNoAdapter(endpoint llm.Endpoint) error {
	return fmt.Errorf("no adapter for provider %q", endpoint.Provider)
}

// ask sends a request that is not streamed and decodes the reply into into.
func (c *Client) ask(ctx context.Context, url string, header http.Header, body, into any) error {
	response, err := post(ctx, c.http, url, header, body)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if err := json.NewDecoder(io.LimitReader(response.Body, maxResponseBytes)).Decode(into); err != nil {
		return llm.ErrFailed
	}
	return nil
}

// baseURL is the one the User chose, else the provider's own.
func baseURL(endpoint llm.Endpoint, own string) string {
	if endpoint.BaseURL != "" {
		return endpoint.BaseURL
	}
	return own
}

// post sends a JSON request and returns a response only when it is a success.
func post(ctx context.Context, client *http.Client, url string, header http.Header, body any) (*http.Response, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encode chat request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(encoded))
	if err != nil {
		return nil, llm.ErrUnreachable
	}
	request.Header = header.Clone()
	request.Header.Set("Content-Type", "application/json")
	response, err := client.Do(request)
	if err != nil {
		return nil, llm.ErrUnreachable
	}
	switch response.StatusCode {
	case http.StatusOK:
		return response, nil
	case http.StatusUnauthorized, http.StatusForbidden:
		err = llm.ErrKeyRefused
	case http.StatusBadRequest:
		err = badRequest(response.Body)
	default:
		err = llm.ErrFailed
	}
	_ = response.Body.Close()
	return nil, err
}

// badRequest tells a key that Gemini refuses, which it does with this status, from other
// bad requests.
func badRequest(body io.Reader) error {
	var refused struct {
		Error struct {
			Details []struct {
				Reason string `json:"reason"`
			} `json:"details"`
		} `json:"error"`
	}
	if json.NewDecoder(io.LimitReader(body, maxResponseBytes)).Decode(&refused) == nil {
		for _, detail := range refused.Error.Details {
			if detail.Reason == "API_KEY_INVALID" {
				return llm.ErrKeyRefused
			}
		}
	}
	return llm.ErrFailed
}
