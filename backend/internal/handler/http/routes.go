// Package http is the REST API.
package http

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"github.com/kitsada8621/sayspend-app/internal/handler/http/middleware"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/response"
)

// NewApp builds the Fiber app. The web app is served from the same origin, so no CORS headers are sent.
func NewApp(logger *slog.Logger) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: response.ErrorHandler(logger)})
	app.Use(requestid.New(), middleware.RequestLog(logger), recover.New(), helmet.New(helmet.Config{XFrameOptions: "DENY"}))
	return app
}
