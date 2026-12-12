package consent

import (
	"context"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// Repository stores the Consents of each User.
type Repository interface {
	// Latest returns the User's most recently accepted Consent of version, and reports false
	// when there is none.
	Latest(ctx context.Context, userID, version string) (entity.Consent, bool, error)
	// Accept records an acceptance, unless one of this version is already in force.
	Accept(ctx context.Context, userID, version string, at time.Time) error
	// Withdraw marks every Consent in force as withdrawn.
	Withdraw(ctx context.Context, userID string, at time.Time) error
}
