// Package label lets a User manage their Categories and Payment Methods.
package label

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// Service manages one kind of Label. userID is always the authenticated User.
type Service struct {
	labels Repository
}

// NewService wires the use case.
func NewService(labels Repository) *Service {
	return &Service{labels: labels}
}

// List returns one page of the User's Labels and how many they have.
func (s *Service) List(ctx context.Context, userID string, page, pageSize int) ([]entity.Label, int, error) {
	labels, total, err := s.labels.List(ctx, userID, (page-1)*pageSize, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("list labels: %w", err)
	}
	return labels, total, nil
}

// FindByName returns the User's Label of a name, whatever its case.
func (s *Service) FindByName(ctx context.Context, userID, name string) (entity.Label, bool, error) {
	found, ok, err := s.labels.FindByName(ctx, userID, strings.TrimSpace(name))
	if err != nil {
		return entity.Label{}, false, fmt.Errorf("find label: %w", err)
	}
	return found, ok, nil
}

// Create adds a Label.
func (s *Service) Create(ctx context.Context, userID, name string) (entity.Label, error) {
	created, err := s.labels.Create(ctx, userID, strings.TrimSpace(name))
	if err != nil {
		return entity.Label{}, writeError("create label", err)
	}
	return created, nil
}

// Rename gives a Label of the User a new name.
func (s *Service) Rename(ctx context.Context, userID, id, name string) (entity.Label, error) {
	name = strings.TrimSpace(name)
	found, err := s.labels.Rename(ctx, userID, id, name)
	if err != nil {
		return entity.Label{}, writeError("rename label", err)
	}
	// Another User's Label looks the same as none.
	if !found {
		return entity.Label{}, &domain.Error{Code: domain.CodeNotFound}
	}
	return entity.Label{ID: id, Name: name}, nil
}

// Delete permanently removes a Label of the User.
func (s *Service) Delete(ctx context.Context, userID, id string) error {
	found, err := s.labels.Delete(ctx, userID, id)
	if err != nil {
		return fmt.Errorf("delete label: %w", err)
	}
	if !found {
		return &domain.Error{Code: domain.CodeNotFound}
	}
	return nil
}

func writeError(action string, err error) error {
	if errors.Is(err, domain.ErrNameTaken) {
		return &domain.Error{Code: domain.CodeConflict, Reason: "name_taken"}
	}
	return fmt.Errorf("%s: %w", action, err)
}
