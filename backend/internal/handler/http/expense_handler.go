package http

import (
	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/handler/http/request"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/response"
	"github.com/kitsada8621/sayspend-app/internal/usecase/expense"
)

// expenseHandler serves Expenses. The User comes from the access token only.
type expenseHandler struct {
	expenses *expense.Service
}

func (h expenseHandler) register(router fiber.Router, path string, guard fiber.Handler) {
	router.Get(path, guard, h.list)
	router.Post(path, guard, h.create)
	router.Post(path+"/from-occurrences", guard, h.recordOccurrences)
	router.Get(path+"/:id", guard, h.get)
	router.Put(path+"/:id", guard, h.update)
	router.Delete(path+"/:id", guard, h.delete)
}

func (h expenseHandler) list(c fiber.Ctx) error {
	query, err := request.ParseExpenseList(c)
	if err != nil {
		return err
	}
	result, err := h.expenses.List(c.Context(), identity(c).UserID, query)
	if err != nil {
		return err
	}
	items := make([]response.Expense, len(result.Expenses))
	for i, found := range result.Expenses {
		items[i] = response.NewExpense(found)
	}
	return response.ExpensePage(c, items, query.Page, query.PageSize, result.TotalItems, result.TotalAmount)
}

func (h expenseHandler) get(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	found, err := h.expenses.Get(c.Context(), identity(c).UserID, id)
	if err != nil {
		return err
	}
	return response.OK(c, response.NewExpense(found))
}

func (h expenseHandler) create(c fiber.Ctx) error {
	var body request.Expense
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	created, err := h.expenses.Create(c.Context(), identity(c).UserID, body.Input())
	if err != nil {
		return err
	}
	return response.Created(c, response.NewExpense(created))
}

func (h expenseHandler) recordOccurrences(c fiber.Ctx) error {
	var body request.RecordOccurrences
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	month, date, items := body.Recording()
	created, err := h.expenses.RecordOccurrences(c.Context(), identity(c).UserID, month, date, items)
	if err != nil {
		return err
	}
	dtos := make([]response.Expense, len(created))
	for i, e := range created {
		dtos[i] = response.NewExpense(e)
	}
	return response.Created(c, dtos)
}

func (h expenseHandler) update(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	var body request.Expense
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	updated, err := h.expenses.Update(c.Context(), identity(c).UserID, id, body.Input())
	if err != nil {
		return err
	}
	return response.OK(c, response.NewExpense(updated))
}

func (h expenseHandler) delete(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	if err := h.expenses.Delete(c.Context(), identity(c).UserID, id); err != nil {
		return err
	}
	return response.OK(c, nil)
}
