// Package api is the HTTP side of the application: it reads requests, calls the service and writes responses.
package api

import (
	"fmt"
	"net/http"
	"notes-manager/internal/note"
)

type Handler struct {
	service *note.Service
}

func NewHandler(service *note.Service) *Handler {
	return &Handler{
		service: service,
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
	return mux
}

func (h *Handler) ping(writer http.ResponseWriter, _ *http.Request) {
	fmt.Fprintln(writer, "pong")
}
