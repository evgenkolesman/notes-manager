package api

import (
	"encoding/json"
	"net/http"
	"notes-manager/internal/note"
	"uuid"
)

// createRequest is what a client may send: the ID is not among it, the application gives it.
type createRequest struct {
	Title   string      `json:"title"`
	Content string      `json:"text"`
	Format  note.Format `json:"format"`
}

func (h *Handler) create(writer http.ResponseWriter, request *http.Request) {
	var body createRequest
	if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
		http.Error(writer, "body is not valid json", http.StatusBadRequest)
		return
	}
	created, err := h.service.Create(request.Context(),
		note.Note{Title: body.Title, Content: body.Content, Format: body.Format})
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, created)
}

func (h *Handler) list(writer http.ResponseWriter, request *http.Request) {
	notes, err := h.service.FindAll(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, notes)
}

func (h *Handler) find(writer http.ResponseWriter, request *http.Request) {
	id, ok := noteID(writer, request)
	if !ok {
		return
	}
	found, err := h.service.Find(request.Context(), id)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, found)
}

func (h *Handler) delete(writer http.ResponseWriter, request *http.Request) {
	id, ok := noteID(writer, request)
	if !ok {
		return
	}
	if err := h.service.Delete(request.Context(), id); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

// noteID reads {id} from the path. When it is not an ID, the response is already written and ok is false.
func noteID(writer http.ResponseWriter, request *http.Request) (id uuid.UUID, ok bool) {
	id, err := uuid.Parse(request.PathValue("id"))
	if err != nil {
		http.Error(writer, "bad id", http.StatusBadRequest)
		return id, false
	}
	return id, true
}
