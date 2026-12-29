package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"notes-manager/internal/agent"
	"notes-manager/internal/note"
)

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status) // headers can be set only before this line
	if err := json.NewEncoder(writer).Encode(value); err != nil {
		log.Println("write response:", err)
	}
}

// writeError is the one place that turns errors of the application into HTTP statuses.
func writeError(writer http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, note.ErrNotFound):
		http.Error(writer, err.Error(), http.StatusNotFound)
	case errors.Is(err, note.ErrEmptyTitle), errors.Is(err, note.ErrBadFormat), errors.Is(err, note.ErrBadJSON):
		http.Error(writer, err.Error(), http.StatusBadRequest)
	case errors.Is(err, agent.ErrModel):
		log.Println(err)
		http.Error(writer, agent.ErrModel.Error(), http.StatusBadGateway)
	default:
		log.Println(err) // the client gets no details of our failures
		http.Error(writer, "internal error", http.StatusInternalServerError)
	}
}
