package http

import (
	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/handler/http/request"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/response"
	"github.com/kitsada8621/sayspend-app/internal/usecase/fixedcost"
)

// fixedCostHandler serves Fixed Costs. The User comes from the access token only.
type fixedCostHandler struct {
	fixedCosts *fixedcost.Service
}

func (h fixedCostHandler) register(router fiber.Router, path string, guard fiber.Handler) {
	router.Get(path, guard, h.list)
	router.Post(path, guard, h.create)
	router.Get(path+"/:id", guard, h.get)
	router.Patch(path+"/:id", guard, h.update)
	router.Put(path+"/:id/active", guard, h.setActive)
	router.Delete(path+"/:id", guard, h.delete)
	router.Patch(path+"/:id/occurrences/:month", guard, h.setOccurrence)
}

func (h fixedCostHandler) list(c fiber.Ctx) error {
	query, err := request.ParseRecurringList(c)
	if err != nil {
		return err
	}
	fixedCosts, total, err := h.fixedCosts.List(c.Context(), identity(c).UserID, query.Active, query.Page, query.PageSize)
	if err != nil {
		return err
	}
	items := make([]response.FixedCost, len(fixedCosts))
	for i, found := range fixedCosts {
		items[i] = response.NewFixedCost(found)
	}
	return response.Page(c, items, query.Page, query.PageSize, total)
}

func (h fixedCostHandler) get(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	found, err := h.fixedCosts.Get(c.Context(), identity(c).UserID, id)
	if err != nil {
		return err
	}
	return response.OK(c, response.NewFixedCost(found))
}

func (h fixedCostHandler) create(c fiber.Ctx) error {
	var body request.FixedCost
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	created, err := h.fixedCosts.Create(c.Context(), identity(c).UserID, body.Input())
	if err != nil {
		return err
	}
	return response.Created(c, response.NewFixedCost(created))
}

func (h fixedCostHandler) update(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	var body request.FixedCostPatch
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	updated, err := h.fixedCosts.Update(c.Context(), identity(c).UserID, id, body.Changes())
	if err != nil {
		return err
	}
	return response.OK(c, response.NewFixedCost(updated))
}

func (h fixedCostHandler) setActive(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	var body request.Active
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	updated, err := h.fixedCosts.SetActive(c.Context(), identity(c).UserID, id, *body.Active)
	if err != nil {
		return err
	}
	return response.OK(c, response.NewFixedCost(updated))
}

func (h fixedCostHandler) delete(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	if err := h.fixedCosts.Delete(c.Context(), identity(c).UserID, id); err != nil {
		return err
	}
	return response.OK(c, nil)
}

func (h fixedCostHandler) occurrences(c fiber.Ctx) error {
	month, err := request.MonthParam(c)
	if err != nil {
		return err
	}
	page, err := request.ParsePage(c)
	if err != nil {
		return err
	}
	occurrences, total, err := h.fixedCosts.Occurrences(c.Context(), identity(c).UserID, month, page.Page, page.PageSize)
	if err != nil {
		return err
	}
	items := make([]response.Occurrence, len(occurrences))
	for i, found := range occurrences {
		items[i] = response.NewOccurrence(found)
	}
	return response.Page(c, items, page.Page, page.PageSize, total)
}

func (h fixedCostHandler) setOccurrence(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	month, err := request.MonthParam(c)
	if err != nil {
		return err
	}
	var body request.OccurrencePatch
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	changed, err := h.fixedCosts.SetOccurrence(c.Context(), identity(c).UserID, id, month, body.Changes())
	if err != nil {
		return err
	}
	return response.OK(c, response.NewOccurrence(changed))
}
