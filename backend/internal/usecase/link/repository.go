package link

import (
	"context"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// Repository stores one-time links. The changes an Admin makes are all or nothing, and
// return domain.ErrActorNotAdmin when actorID is not an active Admin.
type Repository interface {
	// Invite stores an invited User, unless the email has one already, and replaces their
	// unused Invitation with invitation. It returns the User's id, and reports false, storing
	// nothing, when the email belongs to a User who is not invited.
	Invite(ctx context.Context, actorID string, invited entity.User, invitation entity.OneTimeLink) (string, bool, error)
	// IssueReset replaces the unused Reset Link of an active User with reset. It returns the
	// User and reports false when there is none. Nothing is stored unless they are active.
	IssueReset(ctx context.Context, actorID string, reset entity.OneTimeLink) (entity.User, bool, error)
	// Find returns a link and its User, and reports false when there is no such link.
	Find(ctx context.Context, hash []byte) (entity.OneTimeLink, entity.User, bool, error)
	// Consume marks a usable link as used, sets the password of its User, makes an invited
	// User active and ends their sessions. It is all or nothing, returns the User's id, and
	// reports false when the link is not usable at now or the User is not in the stage its
	// purpose needs.
	Consume(ctx context.Context, hash []byte, passwordHash string, now time.Time) (string, bool, error)
}

// PasswordHasher hashes passwords.
type PasswordHasher interface {
	Hash(password string) (string, error)
}

// Mailer sends a plain text email. Its errors must not quote the address or the body.
type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}
