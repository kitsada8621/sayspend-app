package request

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// Label is the body that creates or renames a Category or Payment Method.
type Label struct {
	Name string `json:"name"`
}

// Validate returns one error per invalid field.
func (l Label) Validate() []domain.FieldError {
	name := strings.TrimSpace(l.Name)
	rule := ""
	switch {
	case name == "":
		rule = "required"
	case utf8.RuneCountInString(name) > entity.MaxLabelNameLength:
		rule = "maxLength"
	// The database cannot store a NUL, and no name needs the other control characters.
	case strings.ContainsFunc(name, unicode.IsControl):
		rule = "invalidValue"
	default:
		return nil
	}
	return []domain.FieldError{{Field: "name", Rule: rule}}
}
