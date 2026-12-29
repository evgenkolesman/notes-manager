// Package api is the HTTP side of the application: it reads requests, calls the service and writes responses.
package api

import (
	"fmt"
	"net/http"
	"notes-manager/internal/note"
)

type Handler struct {
	service   *note.Service
	assistant Assistant
}

func NewHandler(service *note.Service, assistant Assistant) *Handler {
	return &Handler{
		service:   service,
		assistant: assistant,
	}
}

// Routes returns everything the application serves.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", h.ping)
	mux.HandleFunc("POST /notes", h.create)
	mux.HandleFunc("GET /notes", h.list)
	mux.HandleFunc("GET /notes/{id}", h.find)
	mux.HandleFunc("DELETE /notes/{id}", h.delete)
	mux.HandleFunc("POST /agent", h.ask)
	return mux
}

func (h *Handler) ping(writer http.ResponseWriter, _ *http.Request) {
	fmt.Fprintln(writer, "pong")
}
