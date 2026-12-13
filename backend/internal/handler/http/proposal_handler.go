package http

import (
	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/handler/http/request"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/response"
	"github.com/kitsada8621/sayspend-app/internal/usecase/proposal"
)

// proposalHandler resolves Proposals. The User comes from the access token only.
type proposalHandler struct {
	proposals *proposal.Service
}

func (h proposalHandler) register(router fiber.Router, path string, guard fiber.Handler) {
	router.Post(path+"/:id/confirm", guard, h.confirm)
	router.Post(path+"/:id/cancel", guard, h.cancel)
}

func (h proposalHandler) confirm(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	userID := identity(c).UserID
	var body request.ConfirmProposal
	// The body is optional.
	if len(c.Body()) > 0 {
		if err := request.Bind(c, &body); err != nil {
			return err
		}
	}
	found, err := h.proposals.Get(c.Context(), userID, id)
	if err != nil {
		return err
	}
	edit, err := body.Edit(found.Entity, found.Action)
	if err != nil {
		return err
	}
	confirmed, err := h.proposals.Confirm(c.Context(), userID, id, edit, body.SecondConfirmation)
	if err != nil {
		return err
	}
	return response.OK(c, response.NewProposal(confirmed))
}

func (h proposalHandler) cancel(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	cancelled, err := h.proposals.Cancel(c.Context(), identity(c).UserID, id)
	if err != nil {
		return err
	}
	return response.OK(c, response.NewProposal(cancelled))
}
