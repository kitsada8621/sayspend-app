package http

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/request"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/response"
	"github.com/kitsada8621/sayspend-app/internal/usecase/chat"
	"github.com/kitsada8621/sayspend-app/internal/usecase/llm"
)

const (
	// Messages per minute and User: each one costs a call to their provider.
	messageLimit = 20
	// A write is how a closed connection is noticed, so one is made this often while the
	// model is silent. It also keeps the proxy from giving up.
	heartbeat = 500 * time.Millisecond
)

// conversationHandler serves the chat. The User comes from the access token only.
type conversationHandler struct {
	chat   *chat.Service
	logger *slog.Logger
}

func (h conversationHandler) register(router fiber.Router, path string, guard fiber.Handler) {
	perUser := limiter.New(limiter.Config{
		Max:          messageLimit,
		Expiration:   time.Minute,
		KeyGenerator: func(c fiber.Ctx) string { return identity(c).UserID },
		LimitReached: func(fiber.Ctx) error { return &domain.Error{Code: domain.CodeRateLimited} },
	})
	router.Get(path, guard, h.list)
	router.Post(path, guard, h.create)
	router.Patch(path+"/:id", guard, h.rename)
	router.Delete(path+"/:id", guard, h.delete)
	router.Get(path+"/:id/messages", guard, h.messages)
	router.Post(path+"/:id/messages", guard, perUser, h.send)
}

func (h conversationHandler) list(c fiber.Ctx) error {
	page, err := request.ParsePage(c)
	if err != nil {
		return err
	}
	found, total, err := h.chat.List(c.Context(), identity(c).UserID, page.Page, page.PageSize)
	if err != nil {
		return err
	}
	items := make([]response.Conversation, len(found))
	for i, conversation := range found {
		items[i] = response.NewConversation(conversation)
	}
	return response.Page(c, items, page.Page, page.PageSize, total)
}

func (h conversationHandler) create(c fiber.Ctx) error {
	created, err := h.chat.Create(c.Context(), identity(c).UserID)
	if err != nil {
		return err
	}
	return response.Created(c, response.NewConversation(created))
}

func (h conversationHandler) rename(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	var body request.ConversationTitle
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	renamed, err := h.chat.Rename(c.Context(), identity(c).UserID, id, strings.TrimSpace(body.Title))
	if err != nil {
		return err
	}
	return response.OK(c, response.NewConversation(renamed))
}

func (h conversationHandler) delete(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	if err := h.chat.Delete(c.Context(), identity(c).UserID, id); err != nil {
		return err
	}
	return response.OK(c, nil)
}

func (h conversationHandler) messages(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	page, err := request.ParsePage(c)
	if err != nil {
		return err
	}
	found, total, err := h.chat.Messages(c.Context(), identity(c).UserID, id, page.Page, page.PageSize)
	if err != nil {
		return err
	}
	items := make([]response.Message, len(found))
	for i, message := range found {
		items[i] = response.NewMessage(message)
	}
	return response.Page(c, items, page.Page, page.PageSize, total)
}

func (h conversationHandler) send(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	var body request.Message
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	// The request context is reused once the handler returns, so the stream takes copies.
	accept := strings.Clone(c.Get(fiber.HeaderAcceptLanguage))
	traceID := strings.Clone(response.TraceID(c))
	reply, err := h.chat.Ask(c.Context(), identity(c).UserID, strings.Clone(id), strings.TrimSpace(body.Content),
		response.Language(accept))
	if err != nil {
		return err
	}
	c.Set(fiber.HeaderContentType, "text/event-stream")
	c.Set(fiber.HeaderCacheControl, "no-store")
	// Tells nginx to pass each event on as it comes.
	c.Set("X-Accel-Buffering", "no")
	return c.SendStreamWriter(func(w *bufio.Writer) {
		h.stream(w, reply, accept, traceID)
	})
}

// stream sends the events of a reply. Only this goroutine writes to w; a failed write means
// the client has left, which stops the generation.
func (h conversationHandler) stream(w *bufio.Writer, reply *chat.Reply, accept, traceID string) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	events := make(chan chat.Event)
	go func() {
		defer close(events)
		// The recover middleware does not reach this goroutine.
		defer func() {
			if recovered := recover(); recovered != nil {
				h.logger.Error("chat reply panicked", "traceId", traceID, "error", fmt.Sprint(recovered))
			}
		}()
		err := reply.Run(ctx, func(event chat.Event) error {
			select {
			case events <- event:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
		if err != nil {
			// A provider that fails is expected; anything else is ours.
			level := slog.LevelError
			if errors.Is(err, llm.ErrFailed) || errors.Is(err, llm.ErrUnreachable) || errors.Is(err, llm.ErrKeyRefused) {
				level = slog.LevelWarn
			}
			h.logger.Log(ctx, level, "chat reply failed", "traceId", traceID, "error", err.Error())
		}
	}()

	ticker := time.NewTicker(heartbeat)
	defer ticker.Stop()
	gone := false
	for {
		var frame string
		select {
		case event, open := <-events:
			if !open {
				return
			}
			data, err := json.Marshal(response.NewChatEvent(event, accept))
			if err != nil {
				h.logger.Error("chat event not encoded", "traceId", traceID, "error", err.Error())
				continue
			}
			frame = "event: " + string(event.Type) + "\ndata: " + string(data) + "\n\n"
		case <-ticker.C:
			frame = ": ping\n\n"
		}
		if gone {
			continue
		}
		if _, err := w.WriteString(frame); err == nil {
			err = w.Flush()
			if err == nil {
				continue
			}
		}
		// Keep draining until Run has stored what was written.
		gone = true
		stop()
	}
}
