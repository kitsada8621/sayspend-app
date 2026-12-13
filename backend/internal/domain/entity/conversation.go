package entity

import "time"

// Limits of a chat, from the API contract.
const (
	MaxConversationTitleLength = 100
	MaxMessageLength           = 4000
	// A Conversation is titled with this much of its first message.
	ConversationTitleFromMessage = 40
)

// Conversation is one thread of chat with the agent.
type Conversation struct {
	ID string
	// Title is empty until the first message.
	Title     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Who wrote a Message.
const (
	FromUser      = "user"
	FromAssistant = "assistant"
)

// Message is one thing said in a Conversation.
type Message struct {
	ID      string
	Role    string
	Content string
	// Proposals are the cards a message of the agent shows.
	Proposals []Proposal
	CreatedAt time.Time
}
