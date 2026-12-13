package llm

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/usecase/chat"
	"github.com/kitsada8621/sayspend-app/internal/usecase/llm"
)

const (
	// The longest one streamed turn may take.
	replyTimeout   = 5 * time.Minute
	maxStreamBytes = 8 << 20
)

// Reply streams one turn of the model. See chat.Model.
func (c *Client) Reply(ctx context.Context, endpoint llm.Endpoint, turns []chat.Turn, tools []chat.Tool,
	mayCall bool, write func(string) error,
) ([]chat.ToolCall, error) {
	switch endpoint.Provider {
	case entity.ProviderAnthropic:
		body, err := anthropicBody(endpoint.Model, turns, tools, mayCall)
		if err != nil {
			return nil, err
		}
		return c.stream(ctx, anthropicURL(endpoint), anthropicHeader(endpoint), body, readAnthropic, write)
	case entity.ProviderGemini:
		body, err := geminiBody(turns, tools, mayCall)
		if err != nil {
			return nil, err
		}
		return c.stream(ctx, geminiURL(endpoint, "streamGenerateContent")+"?alt=sse", geminiHeader(endpoint),
			body, readGemini, write)
	case entity.ProviderOpenAI, entity.ProviderOpenAICompatible:
		if !mayCall {
			tools = nil
		}
		return c.stream(ctx, openAIURL(endpoint), openAIHeader(endpoint),
			openAIBody(endpoint.Model, turns, tools), readStream, write)
	}
	return nil, errNoAdapter(endpoint)
}

type reader func(body io.Reader, write func(string) error) ([]chat.ToolCall, error)

// stream sends a request and reads the reply it streams back.
func (c *Client) stream(ctx context.Context, url string, header http.Header, body any, read reader,
	write func(string) error,
) ([]chat.ToolCall, error) {
	timed, cancel := context.WithTimeout(ctx, replyTimeout)
	defer cancel()
	response, err := post(timed, c.streams, url, header, body)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()

	calls, err := read(io.LimitReader(response.Body, maxStreamBytes), write)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return calls, err
}

// events passes on the data of server-sent events until handle says that the reply is
// complete. A stream that ends before that is a failed one.
func events(body io.Reader, handle func(data string) (done bool, err error)) error {
	lines := bufio.NewScanner(body)
	lines.Buffer(nil, maxResponseBytes)
	for lines.Scan() {
		data, ok := strings.CutPrefix(lines.Text(), "data:")
		if !ok {
			continue
		}
		done, err := handle(strings.TrimSpace(data))
		if err != nil || done {
			return err
		}
	}
	return llm.ErrFailed
}
