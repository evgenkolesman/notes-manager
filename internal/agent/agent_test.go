// The agent over a real database; only the model is replaced by a script.
package agent_test

import (
	"context"
	"errors"
	"notes-manager/internal/agent"
	"notes-manager/internal/note"
	"notes-manager/internal/storage/postgres"
	"notes-manager/internal/testdb"
	"os"
	"slices"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	os.Exit(testdb.Run(m))
}

// scriptedModel answers with the prepared messages one by one and remembers what it was asked.
type scriptedModel struct {
	replies []agent.Message
	asked   [][]agent.Message
}

func (m *scriptedModel) Ask(_ context.Context, messages []agent.Message, _ []agent.Tool) (agent.Message, error) {
	m.asked = append(m.asked, slices.Clone(messages))
	if len(m.replies) == 0 {
		return agent.Message{}, errors.New("the script has ended")
	}
	reply := m.replies[0]
	m.replies = m.replies[1:]
	return reply, nil
}

// toolResult is what the model was told after its first tool call.
func (m *scriptedModel) toolResult(t *testing.T) string {
	t.Helper()
	require.Len(t, m.asked, 2)
	last := m.asked[1][len(m.asked[1])-1]
	require.Equal(t, "tool", last.Role)
	require.Equal(t, "call_1", last.ToolCallID)
	return last.Content
}

func calls(tool, arguments string) agent.Message {
	return agent.Message{Role: "assistant", ToolCalls: []agent.ToolCall{
		{ID: "call_1", Type: "function", Function: agent.FunctionCall{Name: tool, Arguments: arguments}},
	}}
}

func says(text string) agent.Message {
	return agent.Message{Role: "assistant", Content: text}
}

func newService(t *testing.T) *note.Service {
	t.Helper()
	return note.NewService(postgres.NewPostgres(testdb.Pool(t)))
}

func createNote(t *testing.T, service *note.Service, title string) *note.Note {
	t.Helper()
	created, err := service.Create(t.Context(), note.Note{Title: title, Content: "молоко", Format: note.FormatText})
	require.NoError(t, err)
	return created
}

// ask runs the agent with a model that calls one tool and then answers.
func ask(t *testing.T, service *note.Service, tool, arguments string) *scriptedModel {
	t.Helper()
	model := &scriptedModel{replies: []agent.Message{calls(tool, arguments), says("готово")}}
	answer, err := agent.New(model, service).Run(t.Context(), "сделай")
	require.NoError(t, err)
	require.Equal(t, "готово", answer)
	return model
}

func TestAnswersWithoutTools(t *testing.T) {
	model := &scriptedModel{replies: []agent.Message{says("привет")}}

	answer, err := agent.New(model, newService(t)).Run(t.Context(), "поздоровайся")

	require.NoError(t, err)
	assert.Equal(t, "привет", answer)
	require.Len(t, model.asked, 1)
	assert.Equal(t, "system", model.asked[0][0].Role)
	assert.Equal(t, agent.Message{Role: "user", Content: "поздоровайся"}, model.asked[0][1])
}

func TestCreateNoteTool(t *testing.T) {
	service := newService(t)

	model := ask(t, service, "create_note", `{"title":"покупки","text":"хлеб"}`)

	notes, err := service.FindAll(t.Context())
	require.NoError(t, err)
	require.Len(t, notes, 1)
	stored, err := service.Find(t.Context(), notes[0].ID)
	require.NoError(t, err)
	assert.Equal(t, "покупки", stored.Title)
	assert.Equal(t, "хлеб", stored.Content)
	assert.Contains(t, model.toolResult(t), stored.ID.String())
}

func TestListNotesToolGivesNoContent(t *testing.T) {
	service := newService(t)
	created := createNote(t, service, "покупки")

	result := ask(t, service, "list_notes", `{}`).toolResult(t)

	assert.Contains(t, result, created.ID.String())
	assert.Contains(t, result, "покупки")
	assert.NotContains(t, result, "молоко")
}

func TestFindNoteTool(t *testing.T) {
	service := newService(t)
	created := createNote(t, service, "покупки")

	result := ask(t, service, "find_note", `{"id":"`+created.ID.String()+`"}`).toolResult(t)

	assert.Contains(t, result, "молоко")
}

func TestDeleteNoteTool(t *testing.T) {
	service := newService(t)
	created := createNote(t, service, "покупки")

	ask(t, service, "delete_note", `{"id":"`+created.ID.String()+`"}`)

	_, err := service.Find(t.Context(), created.ID)
	assert.ErrorIs(t, err, note.ErrNotFound)
}

func TestMistakesOfTheModelGoBackToIt(t *testing.T) {
	unknown := `{"id":"` + uuid.New().String() + `"}`
	cases := []struct{ name, tool, arguments string }{
		{"no such tool", "drop_database", `{}`},
		{"arguments are not json", "find_note", `{`},
		{"bad id", "find_note", `{"id":"1"}`},
		{"unknown note", "delete_note", unknown},
		{"empty title", "create_note", `{"title":"","text":"x"}`},
	}
	service := newService(t)

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Contains(t, ask(t, service, c.tool, c.arguments).toolResult(t), "error: ")
		})
	}
}

func TestLostDatabaseStopsTheAgent(t *testing.T) {
	service := note.NewService(postgres.NewPostgres(testdb.ClosedPool(t)))
	model := &scriptedModel{replies: []agent.Message{calls("list_notes", `{}`), says("всё хорошо")}}

	_, err := agent.New(model, service).Run(t.Context(), "что там?")

	assert.Error(t, err)
	assert.Len(t, model.asked, 1, "the model must not see our failure")
}

func TestGivesUpAfterFiveSteps(t *testing.T) {
	model := &scriptedModel{replies: slices.Repeat([]agent.Message{calls("list_notes", `{}`)}, 10)}

	answer, err := agent.New(model, newService(t)).Run(t.Context(), "зациклись")

	require.NoError(t, err)
	assert.Equal(t, "не получилось за отведённые шаги", answer)
	assert.Len(t, model.asked, 5)
}

// what the local model really sends now and then instead of a structured call
const writtenCall = "<tool_call>\n<function=list_notes>\n</function>\n</tool_call>"

func TestToolCallWrittenAsTextIsAskedAgain(t *testing.T) {
	model := &scriptedModel{replies: []agent.Message{says(writtenCall), says("готово")}}

	answer, err := agent.New(model, newService(t)).Run(t.Context(), "что там?")

	require.NoError(t, err)
	assert.Equal(t, "готово", answer)
	require.Len(t, model.asked, 2)
	assert.Equal(t, model.asked[0], model.asked[1], "the same question again")
}

func TestModelThatKeepsWritingCallsGivesNoSuchAnswer(t *testing.T) {
	model := &scriptedModel{replies: slices.Repeat([]agent.Message{says(writtenCall)}, 10)}

	answer, err := agent.New(model, newService(t)).Run(t.Context(), "что там?")

	require.NoError(t, err)
	assert.Equal(t, "не получилось за отведённые шаги", answer)
	assert.Len(t, model.asked, 5)
}
