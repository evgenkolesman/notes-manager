package agent

import (
	"context"
	"errors"
)

// ErrModel means the model could not be asked: not running, wrong name, a broken answer.
var ErrModel = errors.New("model is not available")

// Model answers a conversation: with text, or with the tools it wants to be run.
type Model interface {
	Ask(ctx context.Context, messages []Message, tools []Tool) (Message, error)
}

type Message struct {
	Role       string     `json:"role"` // system, user, assistant or tool
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"` // which call a "tool" message answers
}

type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"` // a JSON object written into a string
}
