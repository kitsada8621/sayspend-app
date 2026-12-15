package http

import (
	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/handler/http/request"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/response"
	"github.com/kitsada8621/sayspend-app/internal/usecase/income"
)

// incomeHandler serves Incomes. The User comes from the access token only.
type incomeHandler struct {
	incomes *income.Service
}

func (h incomeHandler) register(router fiber.Router, path string, guard fiber.Handler) {
	router.Get(path, guard, h.list)
	router.Post(path, guard, h.create)
	router.Get(path+"/:id", guard, h.get)
	router.Patch(path+"/:id", guard, h.update)
	router.Put(path+"/:id/active", guard, h.setActive)
	router.Delete(path+"/:id", guard, h.delete)
}

func (h incomeHandler) list(c fiber.Ctx) error {
	query, err := request.ParseRecurringList(c)
	if err != nil {
		return err
	}
	incomes, total, err := h.incomes.List(c.Context(), identity(c).UserID, query.Active, query.Page, query.PageSize)
	if err != nil {
		return err
	}
	items := make([]response.Income, len(incomes))
	for i, found := range incomes {
		items[i] = response.NewIncome(found)
	}
	return response.Page(c, items, query.Page, query.PageSize, total)
}

func (h incomeHandler) get(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	found, err := h.incomes.Get(c.Context(), identity(c).UserID, id)
	if err != nil {
		return err
	}
	return response.OK(c, response.NewIncome(found))
}

func (h incomeHandler) create(c fiber.Ctx) error {
	var body request.Income
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	changes := body.Changes()
	created, err := h.incomes.Create(c.Context(), identity(c).UserID, *changes.Name, *changes.Amount)
	if err != nil {
		return err
	}
	return response.Created(c, response.NewIncome(created))
}

func (h incomeHandler) update(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	var body request.IncomePatch
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	updated, err := h.incomes.Update(c.Context(), identity(c).UserID, id, body.Changes())
	if err != nil {
		return err
	}
	return response.OK(c, response.NewIncome(updated))
}

func (h incomeHandler) setActive(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	var body request.Active
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	updated, err := h.incomes.SetActive(c.Context(), identity(c).UserID, id, *body.Active)
	if err != nil {
		return err
	}
	return response.OK(c, response.NewIncome(updated))
}

func (h incomeHandler) delete(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	if err := h.incomes.Delete(c.Context(), identity(c).UserID, id); err != nil {
		return err
	}
	return response.OK(c, nil)
}
