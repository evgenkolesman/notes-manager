package api_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"notes-manager/internal/agent"
	"notes-manager/internal/api"
	"notes-manager/internal/note"
	"notes-manager/internal/storage/postgres"
	"notes-manager/internal/testdb"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// assistant is a function that stands in for the agent.
type assistant func(ctx context.Context, question string) (string, error)

func (a assistant) Run(ctx context.Context, question string) (string, error) {
	return a(ctx, question)
}

func TestAskTheAgent(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		failure    error
		wantStatus int
		wantBody   string
	}{
		{"answer", `{"text":"привет"}`, nil, http.StatusOK, `{"text":"на: привет"}` + "\n"},
		{"not json", `{`, nil, http.StatusBadRequest, "body is not valid json\n"},
		{"empty question", `{"text":"  "}`, nil, http.StatusBadRequest, "empty question\n"},
		{"no model", `{"text":"x"}`, fmt.Errorf("%w: connection refused", agent.ErrModel),
			http.StatusBadGateway, "model is not available\n"},
		{"other failure", `{"text":"x"}`, errors.New("secret detail"),
			http.StatusInternalServerError, "internal error\n"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stub := assistant(func(_ context.Context, question string) (string, error) {
				return "на: " + question, c.failure
			})

			response := call(t, api.NewHandler(nil, stub).Routes(), http.MethodPost, "/agent", c.body)

			assert.Equal(t, c.wantStatus, response.Code)
			assert.Equal(t, c.wantBody, response.Body.String())
		})
	}
}

// The whole way: HTTP → agent → client of the model → tool → real database. Only the model is a stand-in.
func TestAgentSavesNoteAskedForInWords(t *testing.T) {
	replies := []string{
		`{"choices":[{"message":{"role":"assistant","tool_calls":[{"id":"1","type":"function","function":
		{"name":"create_note","arguments":"{\"title\":\"покупки\",\"text\":\"хлеб\"}"}}]}}]}`,
		`{"choices":[{"message":{"role":"assistant","content":"Записал."}}]}`,
	}
	model := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(writer, replies[0])
		replies = replies[1:]
	}))
	t.Cleanup(model.Close)
	service := note.NewService(postgres.NewPostgres(testdb.Pool(t)))
	routes := api.NewHandler(service, agent.New(agent.NewOpenAI(model.URL, "test-model"), service)).Routes()

	response := call(t, routes, http.MethodPost, "/agent", `{"text":"запиши купить хлеб"}`)

	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	assert.JSONEq(t, `{"text":"Записал."}`, response.Body.String())
	listed := decode[[]note.Note](t, call(t, routes, http.MethodGet, "/notes", ""))
	require.Len(t, listed, 1)
	assert.Equal(t, "покупки", listed[0].Title)
}
