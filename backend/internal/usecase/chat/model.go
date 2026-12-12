package chat

import (
	"context"

	"github.com/kitsada8621/sayspend-app/internal/usecase/llm"
)

// Model is a language model that can call tools.
type Model interface {
	// Reply generates the next turn. It passes text to write as it arrives and returns the
	// tools the model wants called. It fails with the errors of package llm, with what write
	// returned, or with the error of ctx.
	Reply(ctx context.Context, endpoint llm.Endpoint, turns []Turn, tools []Tool, write func(string) error) ([]ToolCall, error)
}

// Turns of a kind that is never stored.
const (
	roleSystem = "system"
	roleTool   = "tool"
)

// Turn is one entry of what the model is given.
type Turn struct {
	Role    string
	Content string
	// ToolCalls are those an assistant turn asked for.
	ToolCalls []ToolCall
	// ToolCallID names the call that a tool turn answers.
	ToolCallID string
}

// Tool is a function the model may ask for.
type Tool struct {
	Name        string
	Description string
	// Parameters is the JSON schema of the arguments.
	Parameters map[string]any
}

// ToolCall is the model asking for a Tool. Arguments is JSON written by the model.
type ToolCall struct {
	ID        string
	Name      string
	Arguments string
}
