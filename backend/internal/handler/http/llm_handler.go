package http

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/request"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/response"
	"github.com/kitsada8621/sayspend-app/internal/usecase/llm"
)

// Connection tests per minute and User: each one makes the server call an address the User chose.
const llmTestLimit = 10

// llmHandler serves LLM settings. The User comes from the access token only.
type llmHandler struct {
	llm *llm.Service
}

func (h llmHandler) register(router fiber.Router, path string, guard fiber.Handler) {
	perUser := limiter.New(limiter.Config{
		Max:          llmTestLimit,
		Expiration:   time.Minute,
		KeyGenerator: func(c fiber.Ctx) string { return identity(c).UserID },
		LimitReached: func(fiber.Ctx) error { return &domain.Error{Code: domain.CodeRateLimited} },
	})
	router.Get(path, guard, h.get)
	router.Put(path, guard, h.save)
	router.Delete(path+"/api-key", guard, h.deleteAPIKey)
	router.Post(path+"/test", guard, perUser, h.test)
}

func (h llmHandler) get(c fiber.Ctx) error {
	settings, found, err := h.llm.Get(c.Context(), identity(c).UserID)
	if err != nil {
		return err
	}
	if !found {
		return response.OK(c, nil)
	}
	return response.OK(c, response.NewLLMSettings(settings))
}

func (h llmHandler) save(c fiber.Ctx) error {
	var body request.LLMSettings
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	saved, err := h.llm.Save(c.Context(), identity(c).UserID, body.Input())
	if err != nil {
		return err
	}
	return response.OK(c, response.NewLLMSettings(saved))
}

func (h llmHandler) test(c fiber.Ctx) error {
	var body request.LLMSettings
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	if err := h.llm.Test(c.Context(), identity(c).UserID, body.Input()); err != nil {
		return err
	}
	return response.OK(c, nil)
}

func (h llmHandler) deleteAPIKey(c fiber.Ctx) error {
	if err := h.llm.DeleteAPIKey(c.Context(), identity(c).UserID); err != nil {
		return err
	}
	return response.OK(c, nil)
}
