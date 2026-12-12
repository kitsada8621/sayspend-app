// Package middleware holds the HTTP middleware.
package middleware

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/handler/http/response"
)

// RequestLog writes one line per request. It logs the route pattern, not the URL,
// because URLs can carry one-time tokens.
func RequestLog(logger *slog.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		if err := c.Next(); err != nil {
			// Write the error response now so the logged status is the final one.
			if err := c.App().Config().ErrorHandler(c, err); err != nil {
				return err
			}
		}
		logger.Info("request",
			"traceId", response.TraceID(c),
			"method", c.Method(),
			"route", c.Route().Path,
			"status", c.Response().StatusCode(),
			"durationMs", time.Since(start).Milliseconds(),
		)
		return nil
	}
}
