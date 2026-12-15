package http

import (
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/request"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/response"
	"github.com/kitsada8621/sayspend-app/internal/usecase/auth"
)

const (
	refreshCookie     = "refresh_token"
	refreshCookiePath = "/api/v1/auth"
)

type authHandler struct {
	auth   *auth.Service
	logger *slog.Logger
}

func (h authHandler) login(c fiber.Ctx) error {
	var body request.Login
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	session, err := h.auth.Login(c.Context(), body.Email, body.Password)
	if err != nil {
		var failure *domain.Error
		if errors.As(err, &failure) {
			switch failure.Code {
			case domain.CodeUnauthorized:
				h.logEvent(c, "loginFailed", "")
			case domain.CodeRateLimited:
				h.logEvent(c, "loginLockedOut", "")
			}
		}
		return err
	}
	h.logEvent(c, "login", session.User.ID)
	return writeSession(c, session)
}

func (h authHandler) refresh(c fiber.Ctx) error {
	session, err := h.auth.Refresh(c.Context(), c.Cookies(refreshCookie))
	if err != nil {
		var reused *auth.TokenReusedError
		if errors.As(err, &reused) {
			h.logEvent(c, "refreshTokenReused", reused.UserID)
		}
		return err
	}
	h.logEvent(c, "refresh", session.User.ID)
	return writeSession(c, session)
}

func (h authHandler) logout(c fiber.Ctx) error {
	who := identity(c)
	if err := h.auth.Logout(c.Context(), who, c.Cookies(refreshCookie)); err != nil {
		return err
	}
	h.logEvent(c, "logout", who.UserID)
	setRefreshCookie(c, "", -1)
	return response.OK(c, nil)
}

func (h authHandler) me(c fiber.Ctx) error {
	user, err := h.auth.Profile(c.Context(), identity(c))
	if err != nil {
		return err
	}
	return response.OK(c, response.NewUser(user))
}

func (h authHandler) updateMe(c fiber.Ctx) error {
	var body request.UpdateMe
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	user, err := h.auth.SetDisplayName(c.Context(), identity(c), body.Name())
	if err != nil {
		return err
	}
	return response.OK(c, response.NewUser(user))
}

func (h authHandler) changePassword(c fiber.Ctx) error {
	var body request.ChangePassword
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	who := identity(c)
	refresh, err := h.auth.ChangePassword(c.Context(), who, body.CurrentPassword, body.NewPassword)
	if err != nil {
		var failure *domain.Error
		if errors.As(err, &failure) {
			switch failure.Code {
			case domain.CodeValidation:
				h.logEvent(c, "passwordChangeFailed", who.UserID)
			case domain.CodeRateLimited:
				h.logEvent(c, "passwordChangeLockedOut", who.UserID)
			}
		}
		return err
	}
	h.logEvent(c, "passwordChanged", who.UserID)
	setRefreshCookie(c, refresh, int(auth.RefreshTokenTTL/time.Second))
	return response.OK(c, nil)
}

// logEvent records an auth event. It never takes an email, a password or a token.
func (h authHandler) logEvent(c fiber.Ctx, event, userID string) {
	h.logger.Info("auth event", "event", event, "userId", userID, "traceId", response.TraceID(c))
}

func writeSession(c fiber.Ctx, session auth.Session) error {
	setRefreshCookie(c, session.RefreshToken, int(auth.RefreshTokenTTL/time.Second))
	c.Set(fiber.HeaderCacheControl, "no-store")
	return response.OK(c, response.AuthToken{
		AccessToken: session.AccessToken,
		ExpiresIn:   int(auth.AccessTokenTTL / time.Second),
		User:        response.NewUser(session.User),
	})
}

// setRefreshCookie stores the token in the browser. A negative maxAge removes it.
func setRefreshCookie(c fiber.Ctx, token string, maxAge int) {
	c.Cookie(&fiber.Cookie{
		Name:     refreshCookie,
		Value:    token,
		Path:     refreshCookiePath,
		MaxAge:   maxAge,
		HTTPOnly: true,
		Secure:   true,
		SameSite: fiber.CookieSameSiteStrictMode,
	})
}

type identityKey struct{}

// requireAuth guards every route registered after it.
func (h authHandler) requireAuth(c fiber.Ctx) error {
	token, ok := strings.CutPrefix(c.Get(fiber.HeaderAuthorization), "Bearer ")
	if !ok {
		return &domain.Error{Code: domain.CodeUnauthorized}
	}
	who, err := h.auth.Authenticate(token)
	if err != nil {
		return err
	}
	c.Locals(identityKey{}, who)
	return c.Next()
}

// requireActiveUser guards the routes on a User's data: an access token outlives a
// deactivation or deletion, so the database is asked.
func (h authHandler) requireActiveUser(c fiber.Ctx) error {
	if _, err := h.auth.Profile(c.Context(), identity(c)); err != nil {
		return err
	}
	return c.Next()
}

// requireAdmin guards the Admin routes. The role is read from the database, not from the token.
func (h authHandler) requireAdmin(c fiber.Ctx) error {
	user, err := h.auth.Profile(c.Context(), identity(c))
	if err != nil {
		return err
	}
	if user.Role != entity.RoleAdmin {
		h.logEvent(c, "accessDenied", user.ID)
		return &domain.Error{Code: domain.CodeForbidden}
	}
	return c.Next()
}

// identity is the User of a request that passed requireAuth.
func identity(c fiber.Ctx) auth.Identity {
	who, _ := c.Locals(identityKey{}).(auth.Identity)
	return who
}
