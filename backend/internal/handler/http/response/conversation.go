package response

import (
	"errors"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain"
	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
	"github.com/kitsada8621/sayspend-app/internal/usecase/chat"
)

// Conversation is a Conversation as the API shows it.
type Conversation struct {
	ID        string    `json:"id"`
	Title     string    `json:"title,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// NewConversation maps a Conversation to its DTO.
func NewConversation(c entity.Conversation) Conversation {
	return Conversation{ID: c.ID, Title: c.Title, CreatedAt: c.CreatedAt.UTC(), UpdatedAt: c.UpdatedAt.UTC()}
}

// Message is a message as the API shows it.
type Message struct {
	ID        string     `json:"id"`
	Role      string     `json:"role"`
	Content   string     `json:"content"`
	Proposals []Proposal `json:"proposals,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
}

// NewMessage maps a message to its DTO.
func NewMessage(m entity.Message) Message {
	var cards []Proposal
	for _, p := range m.Proposals {
		cards = append(cards, NewProposal(p))
	}
	return Message{ID: m.ID, Role: m.Role, Content: m.Content, Proposals: cards, CreatedAt: m.CreatedAt.UTC()}
}

// NewChatEvent maps an event to the data of one server-sent event, with localized texts.
func NewChatEvent(event chat.Event, acceptLanguage string) any {
	switch event.Type {
	case chat.EventStatus:
		return map[string]any{"type": event.Type, "status": event.Status}
	case chat.EventDelta:
		return map[string]any{"type": event.Type, "text": event.Text}
	case chat.EventProposal:
		return map[string]any{"type": event.Type, "proposal": NewProposal(*event.Proposal)}
	case chat.EventDone:
		return map[string]any{
			"type": event.Type, "messageId": event.MessageID, "conversation": NewConversation(event.Conversation),
		}
	default:
		var failure *domain.Error
		if !errors.As(event.Err, &failure) {
			failure = &domain.Error{Code: domain.CodeInternal}
		}
		key := string(failure.Code)
		if failure.Reason != "" {
			key = "reason." + failure.Reason
		}
		return map[string]any{"type": chat.EventError, "code": failure.Code, "message": messages[language(acceptLanguage)][key]}
	}
}
