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

// NewOptionalLabel maps a Label that may be none; none is omitted from the JSON.
func NewOptionalLabel(l *entity.Label) *Label {
	if l == nil {
		return nil
	}
	mapped := NewLabel(*l)
	return &mapped
}
