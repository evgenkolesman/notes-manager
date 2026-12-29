package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"notes-manager/internal/note"
	"uuid"
)

// Notes is what the tools need from the application; *note.Service has it.
type Notes interface {
	Create(ctx context.Context, n note.Note) (*note.Note, error)
	Find(ctx context.Context, id uuid.UUID) (*note.Note, error)
	FindAll(ctx context.Context) ([]note.Note, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// Tool describes a function to the model, in the format of the OpenAI API.
type Tool struct {
	Type     string   `json:"type"`
	Function Function `json:"function"`
}

type Function struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

type parameter struct {
	name        string
	description string
}

var idParameter = parameter{"id", "ID заметки из list_notes"}

// tools is what the model may call. A new tool is a line here and a case in useTool.
var tools = []Tool{
	describe("list_notes", "Показать все заметки: ID и заголовки, без текста"),
	describe("find_note", "Показать одну заметку вместе с текстом", idParameter),
	describe("create_note", "Создать текстовую заметку",
		parameter{"title", "заголовок"}, parameter{"text", "текст заметки"}),
	describe("delete_note", "Удалить заметку, только если пользователь сам об этом просит", idParameter),
}

func describe(name, description string, parameters ...parameter) Tool {
	properties := map[string]any{}
	required := []string{}
	for _, p := range parameters {
		properties[p.name] = map[string]any{"type": "string", "description": p.description}
		required = append(required, p.name)
	}
	return Tool{Type: "function", Function: Function{
		Name:        name,
		Description: description,
		Parameters:  map[string]any{"type": "object", "properties": properties, "required": required},
	}}
}

// errBadCall marks a call the model has built wrong.
var errBadCall = errors.New("bad tool call")

// runTool does what the model asked for and returns the text the model will read.
// A mistake of the model goes back to it, so that it can correct itself.
// A failure of ours (the database is down) stops the agent: the model cannot fix it and need not see it.
func (a *Agent) runTool(ctx context.Context, call ToolCall) (string, error) {
	result, err := a.useTool(ctx, call.Function)
	switch {
	case errors.Is(err, errBadCall), errors.Is(err, note.ErrNotFound), errors.Is(err, note.ErrEmptyTitle):
		return "ошибка: " + err.Error(), nil
	case err != nil:
		return "", fmt.Errorf("tool %s: %w", call.Function.Name, err)
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("tool %s: %w", call.Function.Name, err)
	}
	return string(encoded), nil
}

type arguments struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

func (a *Agent) useTool(ctx context.Context, call FunctionCall) (any, error) {
	var args arguments
	if call.Arguments != "" {
		if err := json.Unmarshal([]byte(call.Arguments), &args); err != nil {
			return nil, fmt.Errorf("%w: arguments are not json", errBadCall)
		}
	}

	switch call.Name {
	case "list_notes":
		return a.notes.FindAll(ctx)
	case "create_note":
		return a.notes.Create(ctx, note.Note{Title: args.Title, Content: args.Text, Format: note.FormatText})
	case "find_note", "delete_note":
		id, err := uuid.Parse(args.ID)
		if err != nil {
			return nil, fmt.Errorf("%w: bad id %q", errBadCall, args.ID)
		}
		if call.Name == "find_note" {
			return a.notes.Find(ctx, id)
		}
		return "удалено", a.notes.Delete(ctx, id)
	default:
		return nil, fmt.Errorf("%w: no tool %q", errBadCall, call.Name)
	}
}
