// The client of the model against a local stand-in of the server.
package agent_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"notes-manager/internal/agent"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// server answers every request with one prepared response and keeps the last request.
func server(t *testing.T, status int, response string) (url string, got *string) {
	t.Helper()
	got = new(string)
	s := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		body, _ := io.ReadAll(request.Body)
		*got = request.Method + " " + request.URL.Path + " " + string(body)
		writer.WriteHeader(status)
		_, _ = io.WriteString(writer, response)
	}))
	t.Cleanup(s.Close)
	return s.URL + "/v1", got
}

func TestOpenAIReadsToolCall(t *testing.T) {
	url, got := server(t, http.StatusOK, `{"choices":[{"message":{"role":"assistant","content":null,"tool_calls":[
		{"id":"call_7","type":"function","function":{"name":"list_notes","arguments":"{}"}}]}}]}`)

	reply, err := agent.NewOpenAI(url, "test-model").Ask(t.Context(),
		[]agent.Message{{Role: "user", Content: "что у меня есть?"}},
		[]agent.Tool{{Type: "function", Function: agent.Function{Name: "list_notes"}}})

	require.NoError(t, err)
	require.Len(t, reply.ToolCalls, 1)
	assert.Equal(t, "call_7", reply.ToolCalls[0].ID)
	assert.Equal(t, "list_notes", reply.ToolCalls[0].Function.Name)
	assert.Contains(t, *got, "POST /v1/chat/completions ")
	assert.Contains(t, *got, `"model":"test-model"`)
	assert.Contains(t, *got, `"content":"что у меня есть?"`)
	assert.Contains(t, *got, `"name":"list_notes"`)
}

func TestOpenAIFailures(t *testing.T) {
	cases := []struct {
		name      string
		status    int
		response  string
		wantInLog string
	}{
		{"server error", http.StatusNotFound, `{"error":"model not found"}`, `status 404: {"error":"model not found"}`},
		{"not json", http.StatusOK, `<html>`, "invalid character"},
		{"no choices", http.StatusOK, `{"choices":[]}`, "without choices"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			url, _ := server(t, c.status, c.response)

			_, err := agent.NewOpenAI(url, "test-model").Ask(t.Context(), nil, nil)

			assert.ErrorIs(t, err, agent.ErrModel)
			assert.ErrorContains(t, err, c.wantInLog)
		})
	}
}

func TestOpenAINotRunning(t *testing.T) {
	_, err := agent.NewOpenAI("http://127.0.0.1:1/v1", "test-model").Ask(t.Context(), nil, nil)

	assert.ErrorIs(t, err, agent.ErrModel)
}
