package http

import (
	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/handler/http/request"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/response"
	"github.com/kitsada8621/sayspend-app/internal/usecase/link"
)

// linkHandler serves the public endpoints of Invitations and Reset Links.
type linkHandler struct {
	links *link.Service
	auth  authHandler
}

func (h linkHandler) check(c fiber.Ctx) error {
	info, err := h.links.Check(c.Context(), c.Params("token"))
	if err != nil {
		return err
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return response.OK(c, response.LinkInfo{Purpose: info.Purpose, Email: info.Email, ExpiresAt: info.ExpiresAt.UTC()})
}

func (h linkHandler) accept(c fiber.Ctx) error {
	var body request.SetPassword
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	userID, err := h.links.Accept(c.Context(), c.Params("token"), body.Password)
	if err != nil {
		return err
	}
	h.auth.logEvent(c, "passwordSetByLink", userID)
	return response.OK(c, nil)
}
