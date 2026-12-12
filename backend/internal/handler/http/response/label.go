package response

import "github.com/kitsada8621/sayspend-app/internal/domain/entity"

// Label is a Category or a Payment Method as the API shows it.
type Label struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// NewLabel maps a Label to its DTO.
func NewLabel(l entity.Label) Label {
	return Label{ID: l.ID, Name: l.Name}
}
