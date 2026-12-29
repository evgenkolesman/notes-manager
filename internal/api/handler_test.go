// Integration tests of the HTTP API: request → routes → service → real Postgres.
package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"notes-manager/internal/api"
	"notes-manager/internal/note"
	"notes-manager/internal/storage/postgres"
	"notes-manager/internal/testdb"
	"os"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	os.Exit(testdb.Run(m))
}

// newAPI returns the whole application over a database without notes.
func newAPI(t *testing.T) http.Handler {
	t.Helper()
	return api.NewHandler(note.NewService(postgres.NewPostgres(testdb.Pool(t))), nil).Routes()
}

func call(t *testing.T, routes http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	routes.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body)))
	return response
}

func decode[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()
	assert.Equal(t, "application/json", response.Header().Get("Content-Type"))
	var value T
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &value))
	return value
}

// createNote posts a note and stops the test if it was not accepted.
func createNote(t *testing.T, routes http.Handler, title string) note.Note {
	t.Helper()
	response := call(t, routes, http.MethodPost, "/notes",
		`{"title":"`+title+`","text":"buy milk","format":"text"}`)
	require.Equal(t, http.StatusCreated, response.Code, response.Body.String())
	return decode[note.Note](t, response)
}

func TestPing(t *testing.T) {
	response := call(t, newAPI(t), http.MethodGet, "/ping", "")

	assert.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, "pong\n", response.Body.String())
}

func TestCreatedNoteCanBeRead(t *testing.T) {
	routes := newAPI(t)

	created := createNote(t, routes, "список")
	response := call(t, routes, http.MethodGet, "/notes/"+created.ID.String(), "")

	assert.Equal(t, "список", created.Title)
	assert.Equal(t, "buy milk", created.Content)
	assert.Equal(t, note.FormatText, created.Format)
	require.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, created, decode[note.Note](t, response))
}

func TestCreateRejectsBadInput(t *testing.T) {
	routes := newAPI(t)
	cases := []struct {
		name string
		body string
		want string
	}{
		{"body is not json", `{`, "body is not valid json"},
		{"no body", ``, "body is not valid json"},
		{"empty title", `{"title":" ","format":"text"}`, note.ErrEmptyTitle.Error()},
		{"unknown format", `{"title":"todo","format":"xml"}`, note.ErrBadFormat.Error()},
		{"broken json content", `{"title":"todo","text":"{","format":"json"}`, note.ErrBadJSON.Error()},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			response := call(t, routes, http.MethodPost, "/notes", c.body)

			assert.Equal(t, http.StatusBadRequest, response.Code)
			assert.Equal(t, c.want+"\n", response.Body.String())
		})
	}

	list := call(t, routes, http.MethodGet, "/notes", "")
	assert.JSONEq(t, `[]`, list.Body.String(), "nothing of the above may be saved")
}

func TestListHidesContent(t *testing.T) {
	routes := newAPI(t)
	createNote(t, routes, "first")
	createNote(t, routes, "second")

	response := call(t, routes, http.MethodGet, "/notes", "")

	require.Equal(t, http.StatusOK, response.Code)
	listed := decode[[]note.Note](t, response)
	require.Len(t, listed, 2)
	assert.Equal(t, "first", listed[0].Title)
	assert.Equal(t, "second", listed[1].Title)
	assert.Empty(t, listed[0].Content)
	assert.Empty(t, listed[1].Content)
}

func TestDeletedNoteIsGone(t *testing.T) {
	routes := newAPI(t)
	created := createNote(t, routes, "todo")
	path := "/notes/" + created.ID.String()

	deleted := call(t, routes, http.MethodDelete, path, "")

	assert.Equal(t, http.StatusNoContent, deleted.Code)
	assert.Empty(t, deleted.Body.String())
	assert.Equal(t, http.StatusNotFound, call(t, routes, http.MethodGet, path, "").Code)
	assert.Equal(t, http.StatusNotFound, call(t, routes, http.MethodDelete, path, "").Code)
}

func TestWrongIDInPath(t *testing.T) {
	routes := newAPI(t)

	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		assert.Equal(t, http.StatusBadRequest, call(t, routes, method, "/notes/abc", "").Code, method)
		unknown := call(t, routes, method, "/notes/"+uuid.New().String(), "")
		assert.Equal(t, http.StatusNotFound, unknown.Code, method)
	}
}

func TestLostDatabaseGivesNoDetails(t *testing.T) {
	routes := api.NewHandler(note.NewService(postgres.NewPostgres(testdb.ClosedPool(t))), nil).Routes()
	path := "/notes/" + uuid.New().String()

	for _, response := range []*httptest.ResponseRecorder{
		call(t, routes, http.MethodPost, "/notes", `{"title":"todo","format":"text"}`),
		call(t, routes, http.MethodGet, "/notes", ""),
		call(t, routes, http.MethodGet, path, ""),
		call(t, routes, http.MethodDelete, path, ""),
	} {
		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "internal error\n", response.Body.String())
	}
}
