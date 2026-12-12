package http

import (
	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/handler/http/request"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/response"
	"github.com/kitsada8621/sayspend-app/internal/usecase/label"
)

// labelHandler serves Categories or Payment Methods. The User comes from the access token only.
type labelHandler struct {
	labels *label.Service
}

func (h labelHandler) register(router fiber.Router, path string, guard fiber.Handler) {
	router.Get(path, guard, h.list)
	router.Post(path, guard, h.create)
	router.Put(path+"/:id", guard, h.rename)
	router.Delete(path+"/:id", guard, h.delete)
}

func (h labelHandler) list(c fiber.Ctx) error {
	query, err := request.ParsePage(c)
	if err != nil {
		return err
	}
	labels, total, err := h.labels.List(c.Context(), identity(c).UserID, query.Page, query.PageSize)
	if err != nil {
		return err
	}
	items := make([]response.Label, len(labels))
	for i, found := range labels {
		items[i] = response.NewLabel(found)
	}
	return response.Page(c, items, query.Page, query.PageSize, total)
}

func (h labelHandler) create(c fiber.Ctx) error {
	var body request.Label
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	created, err := h.labels.Create(c.Context(), identity(c).UserID, body.Name)
	if err != nil {
		return err
	}
	return response.Created(c, response.NewLabel(created))
}

func (h labelHandler) rename(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	var body request.Label
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	renamed, err := h.labels.Rename(c.Context(), identity(c).UserID, id, body.Name)
	if err != nil {
		return err
	}
	return response.OK(c, response.NewLabel(renamed))
}

func (h labelHandler) delete(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	if err := h.labels.Delete(c.Context(), identity(c).UserID, id); err != nil {
		return err
	}
	return response.OK(c, nil)
}
