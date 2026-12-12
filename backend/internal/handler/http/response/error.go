// Package response writes the API envelope.
package response

import (
	"crypto/rand"
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"github.com/kitsada8621/sayspend-app/internal/domain"
)

// envelope is the body of an error response. The field order is part of the contract.
type envelope struct {
	Status  int          `json:"status"`
	Code    domain.Code  `json:"code"`
	Message string       `json:"message"`
	Errors  []fieldError `json:"errors,omitempty"`
	TraceID string       `json:"traceId"`
}

type fieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// statuses is the one place that maps an error code to its HTTP status.
var statuses = map[domain.Code]int{
	domain.CodeValidation:   fiber.StatusBadRequest,
	domain.CodeBadRequest:   fiber.StatusBadRequest,
	domain.CodeUnauthorized: fiber.StatusUnauthorized,
	domain.CodeTokenExpired: fiber.StatusUnauthorized,
	domain.CodeForbidden:    fiber.StatusForbidden,
	domain.CodeNotFound:     fiber.StatusNotFound,
	domain.CodeConflict:     fiber.StatusConflict,
	domain.CodeBusinessRule: fiber.StatusUnprocessableEntity,
	domain.CodeRateLimited:  fiber.StatusTooManyRequests,
	domain.CodeInternal:     fiber.StatusInternalServerError,
}

// ErrorHandler turns every error into a localized envelope and logs it.
func ErrorHandler(logger *slog.Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		failure := toDomainError(err)
		status := statuses[failure.Code]
		locale := messages[language(c.Get(fiber.HeaderAcceptLanguage))]

		body := envelope{
			Status:  status,
			Code:    failure.Code,
			Message: locale[string(failure.Code)],
			TraceID: TraceID(c),
		}
		for _, field := range failure.Fields {
			body.Errors = append(body.Errors, fieldError{Field: field.Field, Message: locale["rule."+field.Rule]})
		}

		level := slog.LevelWarn
		if status >= fiber.StatusInternalServerError {
			level = slog.LevelError
		}
		logger.Log(c.Context(), level, "request failed", "traceId", body.TraceID, "code", body.Code, "error", err.Error())

		return c.Status(status).JSON(body)
	}
}

// TraceID identifies the request in responses and logs.
func TraceID(c fiber.Ctx) string {
	if id := requestid.FromContext(c); id != "" {
		return id
	}
	// Fiber can fail a request before any middleware has run.
	return rand.Text()
}

func toDomainError(err error) *domain.Error {
	var failure *domain.Error
	if errors.As(err, &failure) {
		return failure
	}
	var fiberErr *fiber.Error
	if !errors.As(err, &fiberErr) {
		return &domain.Error{Code: domain.CodeInternal}
	}
	switch {
	case fiberErr.Code == fiber.StatusNotFound || fiberErr.Code == fiber.StatusMethodNotAllowed:
		return &domain.Error{Code: domain.CodeNotFound}
	case fiberErr.Code == fiber.StatusTooManyRequests:
		return &domain.Error{Code: domain.CodeRateLimited}
	case fiberErr.Code >= fiber.StatusInternalServerError:
		return &domain.Error{Code: domain.CodeInternal}
	default:
		return &domain.Error{Code: domain.CodeBadRequest}
	}
}
