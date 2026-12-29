package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

// Assistant answers a question in free words; *agent.Agent does.
type Assistant interface {
	Run(ctx context.Context, question string) (string, error)
}

// message is both the question to the assistant and its answer.
type message struct {
	Text string `json:"text"`
}

func (h *Handler) ask(writer http.ResponseWriter, request *http.Request) {
	var question message
	if err := json.NewDecoder(request.Body).Decode(&question); err != nil {
		http.Error(writer, "body is not valid json", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(question.Text) == "" {
		http.Error(writer, "empty question", http.StatusBadRequest)
		return
	}
	answer, err := h.assistant.Run(request.Context(), question.Text)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, message{Text: answer})
}
