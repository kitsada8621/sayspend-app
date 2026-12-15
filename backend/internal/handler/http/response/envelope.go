package response

import (
	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/domain"
)

// envelope is the body of every response. The field order is part of the contract.
type envelope struct {
	Status  int          `json:"status"`
	Code    domain.Code  `json:"code"`
	Message string       `json:"message"`
	Data    any          `json:"data,omitempty"`
	Meta    any          `json:"meta,omitempty"`
	Errors  []fieldError `json:"errors,omitempty"`
	TraceID string       `json:"traceId"`
}

type fieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

const (
	codeSuccess domain.Code = "SUCCESS"
	codeCreated domain.Code = "CREATED"
)

// PageMeta describes the page of a list.
type PageMeta struct {
	Page       int `json:"page"`
	PageSize   int `json:"pageSize"`
	TotalItems int `json:"totalItems"`
	TotalPages int `json:"totalPages"`
}

// OK writes a 200 envelope. data may be nil.
func OK(c fiber.Ctx, data any) error {
	return success(c, fiber.StatusOK, codeSuccess, data, nil)
}

// Created writes a 201 envelope.
func Created(c fiber.Ctx, data any) error {
	return success(c, fiber.StatusCreated, codeCreated, data, nil)
}

// Page writes a 200 envelope for one page of a list.
func Page(c fiber.Ctx, items any, page, pageSize, totalItems int) error {
	return success(c, fiber.StatusOK, codeSuccess, items, pageMeta(page, pageSize, totalItems))
}

func pageMeta(page, pageSize, totalItems int) PageMeta {
	return PageMeta{Page: page, PageSize: pageSize, TotalItems: totalItems, TotalPages: (totalItems + pageSize - 1) / pageSize}
}

func success(c fiber.Ctx, status int, code domain.Code, data, meta any) error {
	return c.Status(status).JSON(envelope{
		Status:  status,
		Code:    code,
		Message: messages[language(c.Get(fiber.HeaderAcceptLanguage))][string(code)],
		Data:    data,
		Meta:    meta,
		TraceID: TraceID(c),
	})
}
