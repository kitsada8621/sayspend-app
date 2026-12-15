// Package link issues Invitations and Reset Links, and sets passwords through them.
package link

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// Config holds the settings of the links.
type Config struct {
	// BaseURL is where Users open the web app, with no trailing slash.
	BaseURL          string
	InvitationTTL    time.Duration
	PasswordResetTTL time.Duration
	// Mailer is nil when email is off.
	Mailer Mailer
}

// Service is the one-time link use case. Callers that issue links must have checked the Admin role.
type Service struct {
	links  Repository
	hasher PasswordHasher
	now    func() time.Time
	config Config
}

// NewService wires the use case. now is the clock.
func NewService(links Repository, hasher PasswordHasher, now func() time.Time, config Config) *Service {
	return &Service{links: links, hasher: hasher, now: now, config: config}
}

// Email is the text of the message that carries a link, in the language of the request.
type Email struct {
	Subject string
	// Body is followed by the link.
	Body string
}

// Issued is a new link. It is returned once: only its hash is stored.
type Issued struct {
	UserID    string
	Link      string
	ExpiresAt time.Time
	EmailSent bool
	// MailError is why the email failed. The link works all the same.
	MailError error
}

// Info is what the holder of a usable link may know about it.
type Info struct {
	Purpose   entity.LinkPurpose
	Email     string
	ExpiresAt time.Time
}

// Invite creates an invited User, or takes the one the email already has, and issues an Invitation.
func (s *Service) Invite(ctx context.Context, actorID, email string, message Email) (Issued, error) {
	// An invited User cannot log in. The hash of a password nobody knows keeps the column
	// meaningful.
	passwordHash, err := s.hasher.Hash(rand.Text())
	if err != nil {
		return Issued{}, fmt.Errorf("hash password: %w", err)
	}
	invited := entity.User{
		Email:        entity.NormalizeEmail(email),
		PasswordHash: passwordHash,
		Role:         entity.RoleUser,
		Status:       entity.StatusInvited,
	}
	token, invitation := s.newLink(entity.PurposeInvitation, s.config.InvitationTTL)
	userID, ok, err := s.links.Invite(ctx, actorID, invited, invitation)
	if err != nil {
		return Issued{}, changeError("invite user", err)
	}
	if !ok {
		return Issued{}, &domain.Error{Code: domain.CodeConflict, Reason: "email_taken"}
	}
	return s.deliver(ctx, userID, invited.Email, token, invitation.ExpiresAt, message), nil
}

// IssueReset issues a Reset Link for another active User.
func (s *Service) IssueReset(ctx context.Context, actorID, targetID string, message Email) (Issued, error) {
	if actorID == targetID {
		return Issued{}, &domain.Error{Code: domain.CodeBusinessRule, Reason: "own_password"}
	}
	token, reset := s.newLink(entity.PurposePasswordReset, s.config.PasswordResetTTL)
	reset.UserID = targetID
	user, found, err := s.links.IssueReset(ctx, actorID, reset)
	if err != nil {
		return Issued{}, changeError("issue reset link", err)
	}
	if !found {
		return Issued{}, &domain.Error{Code: domain.CodeNotFound}
	}
	if user.Status != entity.StatusActive {
		return Issued{}, &domain.Error{Code: domain.CodeBusinessRule}
	}
	return s.deliver(ctx, targetID, user.Email, token, reset.ExpiresAt, message), nil
}

// Check reports what a link is for, when it can still be used.
func (s *Service) Check(ctx context.Context, token string) (Info, error) {
	link, user, found, err := s.links.Find(ctx, hashToken(token))
	if err != nil {
		return Info{}, fmt.Errorf("find link: %w", err)
	}
	switch {
	case !found:
		return Info{}, &domain.Error{Code: domain.CodeNotFound, Reason: "link_invalid"}
	case !link.UsedAt.IsZero():
		return Info{}, rejected("link_used")
	case !s.now().Before(link.ExpiresAt):
		return Info{}, rejected("link_expired")
	case user.Status != link.Purpose.RequiredStatus():
		return Info{}, rejected("link_invalid")
	}
	return Info{Purpose: link.Purpose, Email: user.Email, ExpiresAt: link.ExpiresAt}, nil
}

// Accept sets the password through a link, once. It returns the id of the User.
func (s *Service) Accept(ctx context.Context, token, password string) (string, error) {
	// Refusing a bad link first keeps it from costing a password hash.
	if _, err := s.Check(ctx, token); err != nil {
		return "", err
	}
	passwordHash, err := s.hasher.Hash(password)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	userID, consumed, err := s.links.Consume(ctx, hashToken(token), passwordHash, s.now())
	if err != nil {
		return "", fmt.Errorf("use link: %w", err)
	}
	if !consumed {
		// The link stopped being usable since the check: say why.
		if _, err := s.Check(ctx, token); err != nil {
			return "", err
		}
		return "", rejected("link_invalid")
	}
	return userID, nil
}

func (s *Service) newLink(purpose entity.LinkPurpose, ttl time.Duration) (string, entity.OneTimeLink) {
	token := rand.Text() + rand.Text()
	return token, entity.OneTimeLink{Hash: hashToken(token), Purpose: purpose, ExpiresAt: s.now().Add(ttl)}
}

// deliver builds the URL and emails it when email is on. The token is in the fragment, which
// browsers leave out of the request for the page.
func (s *Service) deliver(ctx context.Context, userID, email, token string, expiresAt time.Time, message Email) Issued {
	issued := Issued{UserID: userID, Link: s.config.BaseURL + "/set-password#" + token, ExpiresAt: expiresAt}
	if s.config.Mailer == nil {
		return issued
	}
	issued.MailError = s.config.Mailer.Send(ctx, email, message.Subject, message.Body+"\n\n"+issued.Link)
	issued.EmailSent = issued.MailError == nil
	return issued
}

func rejected(reason string) error {
	return &domain.Error{Code: domain.CodeBusinessRule, Reason: reason}
}

func changeError(action string, err error) error {
	// The Admin lost the role after the request was let in.
	if errors.Is(err, domain.ErrActorNotAdmin) {
		return &domain.Error{Code: domain.CodeUnauthorized}
	}
	return fmt.Errorf("%s: %w", action, err)
}

// hashToken needs no salt or stretching: the token is long and random.
func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
