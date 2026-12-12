// Package consent records whether a User lets their data go to an LLM.
package consent

import (
	"context"
	"fmt"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// Service manages Consents. userID is always the authenticated User.
type Service struct {
	consents Repository
	now      func() time.Time
}

// NewService wires the use case.
func NewService(consents Repository, now func() time.Time) *Service {
	return &Service{consents: consents, now: now}
}

// State is where a User stands on the current Consent version.
type State struct {
	CurrentVersion string
	Accepted       bool
	// AcceptedAt is set while Accepted, WithdrawnAt after a withdrawal.
	AcceptedAt  *time.Time
	WithdrawnAt *time.Time
}

// Get returns the User's state.
func (s *Service) Get(ctx context.Context, userID string) (State, error) {
	state := State{CurrentVersion: entity.ConsentVersion}
	latest, found, err := s.consents.Latest(ctx, userID, entity.ConsentVersion)
	if err != nil {
		return State{}, fmt.Errorf("find consent: %w", err)
	}
	switch {
	case !found:
	case latest.WithdrawnAt != nil:
		state.WithdrawnAt = latest.WithdrawnAt
	default:
		state.Accepted, state.AcceptedAt = true, &latest.AcceptedAt
	}
	return state, nil
}

// Accept records that the User accepts version, which must be the current one.
func (s *Service) Accept(ctx context.Context, userID, version string) (State, error) {
	if version != entity.ConsentVersion {
		return State{}, &domain.Error{Code: domain.CodeBusinessRule, Reason: "consent_version"}
	}
	if err := s.consents.Accept(ctx, userID, version, s.now().UTC()); err != nil {
		return State{}, fmt.Errorf("accept consent: %w", err)
	}
	return s.Get(ctx, userID)
}

// Withdraw ends the User's Consent.
func (s *Service) Withdraw(ctx context.Context, userID string) (State, error) {
	if err := s.consents.Withdraw(ctx, userID, s.now().UTC()); err != nil {
		return State{}, fmt.Errorf("withdraw consent: %w", err)
	}
	return s.Get(ctx, userID)
}

// Accepted reports whether the User's data may go to an LLM.
func (s *Service) Accepted(ctx context.Context, userID string) (bool, error) {
	state, err := s.Get(ctx, userID)
	return state.Accepted, err
}
