package request

import (
	"strings"
	"unicode"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// ConversationTitle is the body of PATCH /conversations/{id}.
type ConversationTitle struct {
	Title string `json:"title"`
}

// Validate returns one error per invalid field.
func (t ConversationTitle) Validate() []domain.FieldError {
	if rule := textRule(strings.TrimSpace(t.Title), entity.MaxConversationTitleLength, unicode.IsControl); rule != "" {
		return []domain.FieldError{{Field: "title", Rule: rule}}
	}
	return nil
}

// Message is the body of POST /conversations/{id}/messages.
type Message struct {
	Content string `json:"content"`
}

// Validate returns one error per invalid field.
func (m Message) Validate() []domain.FieldError {
	// A message may run over several lines.
	forbidden := func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' }
	if rule := textRule(strings.TrimSpace(m.Content), entity.MaxMessageLength, forbidden); rule != "" {
		return []domain.FieldError{{Field: "content", Rule: rule}}
	}
	return nil
}
