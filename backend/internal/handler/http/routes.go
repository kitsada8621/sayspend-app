// Package http is the REST API.
package http

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/middleware"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/response"
	"github.com/kitsada8621/sayspend-app/internal/usecase/auth"
	"github.com/kitsada8621/sayspend-app/internal/usecase/chat"
	"github.com/kitsada8621/sayspend-app/internal/usecase/consent"
	"github.com/kitsada8621/sayspend-app/internal/usecase/expense"
	"github.com/kitsada8621/sayspend-app/internal/usecase/fixedcost"
	"github.com/kitsada8621/sayspend-app/internal/usecase/income"
	"github.com/kitsada8621/sayspend-app/internal/usecase/label"
	"github.com/kitsada8621/sayspend-app/internal/usecase/link"
	"github.com/kitsada8621/sayspend-app/internal/usecase/llm"
	"github.com/kitsada8621/sayspend-app/internal/usecase/month"
	"github.com/kitsada8621/sayspend-app/internal/usecase/proposal"
	"github.com/kitsada8621/sayspend-app/internal/usecase/user"
)

// Failed requests per minute and address on the endpoints that need no access token.
const publicAuthLimit = 30

// NewApp builds the Fiber app. The web app is served from the same origin, so no CORS headers are sent.
func NewApp(
	logger *slog.Logger,
	service *auth.Service,
	users *user.Service,
	links *link.Service,
	categories *label.Service,
	paymentMethods *label.Service,
	expenses *expense.Service,
	incomes *income.Service,
	fixedCosts *fixedcost.Service,
	months *month.Service,
	consents *consent.Service,
	llmSettings *llm.Service,
	conversations *chat.Service,
	proposals *proposal.Service,
) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: response.ErrorHandler(logger),
		// The api is only reachable through the web proxy, which names the client in X-Real-IP.
		TrustProxy:       true,
		TrustProxyConfig: fiber.TrustProxyConfig{Private: true, Loopback: true},
		ProxyHeader:      "X-Real-IP",
	})
	app.Use(requestid.New(), middleware.RequestLog(logger), recover.New(), helmet.New(helmet.Config{XFrameOptions: "DENY"}))

	handler := authHandler{auth: service, logger: logger}
	api := app.Group("/api/v1")
	// Public routes come first. Everything registered after requireAuth needs an access token.
	api.Post("/auth/login", publicAuthLimiter(), handler.login)
	api.Post("/auth/refresh", publicAuthLimiter(), handler.refresh)
	oneTime := linkHandler{links: links, auth: handler}
	api.Get("/auth/links/:token", publicAuthLimiter(), oneTime.check)
	api.Post("/auth/links/:token", publicAuthLimiter(), oneTime.accept)
	api.Use(handler.requireAuth)
	api.Post("/auth/logout", handler.logout)
	api.Get("/me", handler.me)
	api.Put("/me", handler.updateMe)
	api.Put("/me/password", handler.changePassword)

	labelHandler{labels: categories}.register(api, "/categories", handler.requireActiveUser)
	labelHandler{labels: paymentMethods}.register(api, "/payment-methods", handler.requireActiveUser)

	expenseHandler{expenses: expenses}.register(api, "/expenses", handler.requireActiveUser)
	incomeHandler{incomes: incomes}.register(api, "/incomes", handler.requireActiveUser)
	fixedCost := fixedCostHandler{fixedCosts: fixedCosts}
	fixedCost.register(api, "/fixed-costs", handler.requireActiveUser)
	api.Get("/months/:month/occurrences", handler.requireActiveUser, fixedCost.occurrences)
	monthTotals := monthHandler{months: months}
	api.Get("/months/:month/summary", handler.requireActiveUser, monthTotals.summary)
	api.Get("/dashboard", handler.requireActiveUser, monthTotals.dashboard)

	consentHandler{consents: consents}.register(api, "/consent", handler.requireActiveUser)
	llmHandler{llm: llmSettings}.register(api, "/llm-settings", handler.requireActiveUser)

	conversationHandler{chat: conversations, logger: logger}.register(api, "/conversations", handler.requireActiveUser)

	proposalHandler{proposals: proposals}.register(api, "/proposals", handler.requireActiveUser)

	admin := adminHandler{users: users, links: links, logger: logger}
	adminAPI := api.Group("/admin", handler.requireAdmin)
	adminAPI.Post("/invitations", admin.invite)
	adminAPI.Get("/users", admin.listUsers)
	adminAPI.Post("/users", admin.createUser)
	adminAPI.Put("/users/:id/status", admin.setUserStatus)
	adminAPI.Post("/users/:id/password-reset", admin.resetPassword)
	adminAPI.Delete("/users/:id", admin.deleteUser)
	return app
}

// publicAuthLimiter counts on its own, so page reloads do not use up the login budget.
func publicAuthLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        publicAuthLimit,
		Expiration: time.Minute,
		// Only failures count: many Users can share one address behind a proxy.
		SkipSuccessfulRequests: true,
		LimitReached:           func(fiber.Ctx) error { return &domain.Error{Code: domain.CodeRateLimited} },
	})
}
