// Package proposal holds the changes the agent suggests until the User decides on them.
package proposal

import (
	"context"
	"fmt"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/domain/valueobject"
	"github.com/kitsada8621/sayspend-app/internal/usecase/expense"
	"github.com/kitsada8621/sayspend-app/internal/usecase/label"
)

// Service manages Proposals. userID is always the authenticated User.
type Service struct {
	proposals      Repository
	expenses       *expense.Service
	categories     *label.Service
	paymentMethods *label.Service
	clock          valueobject.Clock
	now            func() time.Time
}

// NewService wires the use case.
func NewService(proposals Repository, expenses *expense.Service, categories, paymentMethods *label.Service,
	clock valueobject.Clock, now func() time.Time,
) *Service {
	return &Service{
		proposals: proposals, expenses: expenses, categories: categories, paymentMethods: paymentMethods,
		clock: clock, now: now,
	}
}

// Edit is what the User made of a Proposal in the form, in place of what was proposed.
type Edit struct {
	// Expense is set for an Expense Proposal, with NewCategory when a Category is created
	// for it.
	Expense     *expense.Input
	NewCategory string
	// Name is set for a Category Proposal.
	Name string
}

// Get returns one Proposal of the User.
func (s *Service) Get(ctx context.Context, userID, id string) (entity.Proposal, error) {
	found, ok, err := s.proposals.Find(ctx, userID, id)
	if err != nil {
		return entity.Proposal{}, fmt.Errorf("find proposal: %w", err)
	}
	if !ok {
		return entity.Proposal{}, notFound()
	}
	return found, nil
}

// Confirm applies a pending Proposal, checked against the records as they are now. edit is
// nil to apply it as proposed. When it cannot be applied it stays pending.
func (s *Service) Confirm(ctx context.Context, userID, id string, edit *Edit) (entity.Proposal, error) {
	return s.resolve(ctx, userID, id, func(p entity.Proposal, records Records) (entity.Proposal, error) {
		p.Status = entity.ProposalConfirmed
		if p.Entity == entity.ProposalCategory {
			return applyCategory(ctx, userID, p, edit, label.NewService(records.Categories))
		}
		return applyExpense(ctx, userID, p, edit,
			expense.NewService(records.Expenses, s.clock), label.NewService(records.Categories))
	})
}

// Cancel drops a pending Proposal.
func (s *Service) Cancel(ctx context.Context, userID, id string) (entity.Proposal, error) {
	return s.resolve(ctx, userID, id, func(p entity.Proposal, _ Records) (entity.Proposal, error) {
		p.Status = entity.ProposalCancelled
		return p, nil
	})
}

// resolve runs decide on a Proposal that is still pending.
func (s *Service) resolve(ctx context.Context, userID, id string,
	decide func(entity.Proposal, Records) (entity.Proposal, error),
) (entity.Proposal, error) {
	resolved, found, err := s.proposals.Resolve(ctx, userID, id,
		func(p entity.Proposal, records Records) (entity.Proposal, error) {
			if p.Status != entity.ProposalPending {
				return p, &domain.Error{Code: domain.CodeConflict, Reason: "proposal_resolved"}
			}
			at := s.now().UTC()
			p.ResolvedAt = &at
			return decide(p, records)
		})
	if err != nil {
		return entity.Proposal{}, fmt.Errorf("resolve proposal: %w", err)
	}
	if !found {
		return entity.Proposal{}, notFound()
	}
	return resolved, nil
}

// Another User's Proposal looks the same as none.
func notFound() error { return &domain.Error{Code: domain.CodeNotFound} }

// What a Proposal refers to is gone.
func stale() error { return &domain.Error{Code: domain.CodeBusinessRule, Reason: "proposal_stale"} }
