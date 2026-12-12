package http

import (
	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/handler/http/request"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/response"
	"github.com/kitsada8621/sayspend-app/internal/usecase/consent"
)

// consentHandler serves the User's Consent.
type consentHandler struct {
	consents *consent.Service
}

func (h consentHandler) register(router fiber.Router, path string, guard fiber.Handler) {
	router.Get(path, guard, h.get)
	router.Post(path, guard, h.accept)
	router.Delete(path, guard, h.withdraw)
}

func (h consentHandler) get(c fiber.Ctx) error {
	state, err := h.consents.Get(c.Context(), identity(c).UserID)
	if err != nil {
		return err
	}
	return response.OK(c, response.NewConsent(state))
}

func (h consentHandler) accept(c fiber.Ctx) error {
	var body request.AcceptConsent
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	state, err := h.consents.Accept(c.Context(), identity(c).UserID, body.Version)
	if err != nil {
		return err
	}
	return response.OK(c, response.NewConsent(state))
}

func (h consentHandler) withdraw(c fiber.Ctx) error {
	state, err := h.consents.Withdraw(c.Context(), identity(c).UserID)
	if err != nil {
		return err
	}
	return response.OK(c, response.NewConsent(state))
}
