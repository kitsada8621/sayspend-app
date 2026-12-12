package chat

import (
	"context"
	"time"

	"github.com/kitsada8621/sayspend-app/internal/domain/entity"
)

// Match is a message that contains a searched text.
type Match struct {
	// Title is that of its Conversation.
	Title string
	Role  string
	// Excerpt is the part of the message around the text.
	Excerpt string
	SentAt  time.Time
}

// Repository stores Conversations. Every method sees only the Conversations of userID, and
// reports false when the User has no such Conversation.
type Repository interface {
	// List returns a page, the latest active first, and how many there are.
	List(ctx context.Context, userID string, offset, limit int) ([]entity.Conversation, int, error)
	Find(ctx context.Context, userID, id string) (entity.Conversation, bool, error)
	Create(ctx context.Context, userID string, at time.Time) (entity.Conversation, error)
	Rename(ctx context.Context, userID, id, title string) (entity.Conversation, bool, error)
	Delete(ctx context.Context, userID, id string) (bool, error)
	// Messages returns a page, oldest first, and how many there are.
	Messages(ctx context.Context, userID, id string, offset, limit int) ([]entity.Message, int, error)
	// Recent returns the last messages, oldest first.
	Recent(ctx context.Context, userID, id string, limit int) ([]entity.Message, error)
	// Search returns a page of the messages that contain text, whatever its case, newest
	// first, and how many there are. The Conversation exceptID is not searched.
	Search(ctx context.Context, userID, exceptID, text string, offset, limit int) ([]Match, int, error)
	// Add stores a message and marks the Conversation active at its time. A Conversation
	// without a title takes title, unless that is empty.
	Add(ctx context.Context, userID, id string, message entity.Message, title string) (messageID string, conversation entity.Conversation, found bool, err error)
}
