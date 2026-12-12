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
	Errors  []fieldError `json:"errors,omitempty"`
	TraceID string       `json:"traceId"`
}

type fieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

const codeSuccess domain.Code = "SUCCESS"

// OK writes a 200 envelope. data may be nil.
func OK(c fiber.Ctx, data any) error {
	return c.JSON(envelope{
		Status:  fiber.StatusOK,
		Code:    codeSuccess,
		Message: messages[language(c.Get(fiber.HeaderAcceptLanguage))][string(codeSuccess)],
		Data:    data,
		TraceID: TraceID(c),
	})
}
