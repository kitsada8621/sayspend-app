package request

import (
	"strings"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// Label is the body that creates or renames a Category or Payment Method.
type Label struct {
	Name string `json:"name"`
}

// Validate returns one error per invalid field.
func (l Label) Validate() []domain.FieldError {
	if rule := domain.TextRule(strings.TrimSpace(l.Name), entity.MaxLabelNameLength); rule != "" {
		return []domain.FieldError{{Field: "name", Rule: rule}}
	}
	return nil
}
