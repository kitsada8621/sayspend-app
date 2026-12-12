package http

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/request"
	"github.com/kitsada8621/sayspend-app/internal/handler/http/response"
	"github.com/kitsada8621/sayspend-app/internal/usecase/link"
	"github.com/kitsada8621/sayspend-app/internal/usecase/user"
)

type adminHandler struct {
	users  *user.Service
	links  *link.Service
	logger *slog.Logger
}

func (h adminHandler) listUsers(c fiber.Ctx) error {
	query, err := request.ParseUserList(c)
	if err != nil {
		return err
	}
	users, total, err := h.users.List(c.Context(), query.Status, query.Page, query.PageSize)
	if err != nil {
		return err
	}
	items := make([]response.User, len(users))
	for i, found := range users {
		items[i] = response.NewUser(found)
	}
	return response.Page(c, items, query.Page, query.PageSize, total)
}

func (h adminHandler) createUser(c fiber.Ctx) error {
	var body request.CreateUser
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	created, password, err := h.users.Create(c.Context(), body.Email)
	if err != nil {
		return err
	}
	h.logEvent(c, "userCreated", created.ID)
	c.Set(fiber.HeaderCacheControl, "no-store")
	return response.Created(c, response.CreatedUser{User: response.NewUser(created), TemporaryPassword: password})
}

func (h adminHandler) setUserStatus(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	var body request.UserStatus
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	changed, err := h.users.SetStatus(c.Context(), identity(c).UserID, id, body.Status)
	if err != nil {
		return err
	}
	h.logEvent(c, "userStatusChanged", changed.ID)
	return response.OK(c, response.NewUser(changed))
}

func (h adminHandler) deleteUser(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	if err := h.users.Delete(c.Context(), identity(c).UserID, id); err != nil {
		return err
	}
	h.logEvent(c, "userDeleted", id)
	return response.OK(c, nil)
}

func (h adminHandler) invite(c fiber.Ctx) error {
	var body request.CreateUser
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	issued, err := h.links.Invite(c.Context(), identity(c).UserID, body.Email, linkEmail(c, entity.PurposeInvitation))
	if err != nil {
		return err
	}
	h.logLink(c, "invitationIssued", issued)
	c.Set(fiber.HeaderCacheControl, "no-store")
	return response.Created(c, newLinkResult(issued))
}

func (h adminHandler) resetPassword(c fiber.Ctx) error {
	id, err := request.ID(c)
	if err != nil {
		return err
	}
	var body request.PasswordReset
	if err := request.Bind(c, &body); err != nil {
		return err
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	if body.Method == request.ResetByTemporaryPassword {
		password, err := h.users.ResetPassword(c.Context(), identity(c).UserID, id)
		if err != nil {
			return err
		}
		h.logEvent(c, "temporaryPasswordIssued", id)
		return response.OK(c, response.TemporaryPassword{Method: body.Method, TemporaryPassword: password})
	}
	issued, err := h.links.IssueReset(c.Context(), identity(c).UserID, id, linkEmail(c, entity.PurposePasswordReset))
	if err != nil {
		return err
	}
	h.logLink(c, "resetLinkIssued", issued)
	return response.OK(c, response.ResetLink{Method: body.Method, LinkResult: newLinkResult(issued)})
}

// linkEmail is the message that carries a link, in the language of the Admin's request.
func linkEmail(c fiber.Ctx, purpose entity.LinkPurpose) link.Email {
	return link.Email{
		Subject: response.Text(c, "mail."+string(purpose)+".subject"),
		Body:    response.Text(c, "mail."+string(purpose)+".body"),
	}
}

func (h adminHandler) logLink(c fiber.Ctx, event string, issued link.Issued) {
	h.logEvent(c, event, issued.UserID)
	if issued.MailError != nil {
		h.logger.Error("email not sent", "error", issued.MailError.Error(), "userId", issued.UserID, "traceId", response.TraceID(c))
	}
}

func newLinkResult(issued link.Issued) response.LinkResult {
	return response.LinkResult{Link: issued.Link, ExpiresAt: issued.ExpiresAt.UTC(), EmailSent: issued.EmailSent}
}

// logEvent records what an Admin did to which User. It never takes an email or a password.
func (h adminHandler) logEvent(c fiber.Ctx, event, targetID string) {
	h.logger.Info("admin event", "event", event, "adminId", identity(c).UserID, "userId", targetID, "traceId", response.TraceID(c))
}
