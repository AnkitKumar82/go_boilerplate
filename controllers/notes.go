package controllers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

// maxNoteBodyBytes bounds the size of request bodies accepted by the notes
// endpoints to prevent memory exhaustion from oversized payloads.
const maxNoteBodyBytes = 1 << 20 // 1 MiB

// notesPath is the collection route prefix for the notes API.
const notesPath = "/api/v1/notes"

// notesHandler serves the in-memory notes CRUD API. It separates HTTP
// handling from storage: all persistence goes through the NoteStore.
type notesHandler struct {
	store *NoteStore
}

// ServeHTTP dispatches requests to the appropriate notes operation based on
// the request method and path.
func (h *notesHandler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	id, ok := noteIDFromPath(req.URL.Path)
	if !ok {
		// Nested paths such as /api/v1/notes/1/2 never match a note.
		writeError(w, http.StatusNotFound, "note not found")
		return
	}

	if id == "" {
		h.serveCollection(w, req)
		return
	}

	h.serveItem(w, req, id)
}

// serveCollection handles GET and POST on /api/v1/notes.
func (h *notesHandler) serveCollection(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodGet:
		h.listNotes(w, req)
	case http.MethodPost:
		h.createNote(w, req)
	default:
		methodNotAllowed(w, http.MethodGet, http.MethodPost)
	}
}

// serveItem handles GET, PUT and DELETE on /api/v1/notes/{id}.
func (h *notesHandler) serveItem(w http.ResponseWriter, req *http.Request, id string) {
	switch req.Method {
	case http.MethodGet:
		h.getNote(w, req, id)
	case http.MethodPut:
		h.updateNote(w, req, id)
	case http.MethodDelete:
		h.deleteNote(w, req, id)
	default:
		methodNotAllowed(w, http.MethodGet, http.MethodPut, http.MethodDelete)
	}
}

// listNotes returns all notes as a JSON array.
func (h *notesHandler) listNotes(w http.ResponseWriter, req *http.Request) {
	notes := h.store.List()
	if notes == nil {
		notes = []Note{}
	}

	writeJSON(w, http.StatusOK, notes)
}

// createNote stores a new note and returns it with 201 Created.
func (h *notesHandler) createNote(w http.ResponseWriter, req *http.Request) {
	input, ok := decodeNoteInput(w, req)
	if !ok {
		return
	}

	note := h.store.Create(input.Title, input.Content)
	writeJSON(w, http.StatusCreated, note)
}

// getNote returns the note with the given ID, or 404 when it does not exist.
func (h *notesHandler) getNote(w http.ResponseWriter, req *http.Request, id string) {
	note, ok := h.store.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "note not found")
		return
	}

	writeJSON(w, http.StatusOK, note)
}

// updateNote replaces an existing note and returns it, or 404 when it does
// not exist.
func (h *notesHandler) updateNote(w http.ResponseWriter, req *http.Request, id string) {
	input, ok := decodeNoteInput(w, req)
	if !ok {
		return
	}

	note, ok := h.store.Update(id, input.Title, input.Content)
	if !ok {
		writeError(w, http.StatusNotFound, "note not found")
		return
	}

	writeJSON(w, http.StatusOK, note)
}

// deleteNote removes the note with the given ID and returns 204 No Content,
// or 404 when it does not exist.
func (h *notesHandler) deleteNote(w http.ResponseWriter, req *http.Request, id string) {
	if !h.store.Delete(id) {
		writeError(w, http.StatusNotFound, "note not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// noteInput is the request body accepted by POST and PUT.
type noteInput struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

// decodeNoteInput reads and validates a note request body. It writes the
// appropriate error response and returns false when the body is invalid.
func decodeNoteInput(w http.ResponseWriter, req *http.Request) (noteInput, bool) {
	var input noteInput

	decoder := json.NewDecoder(http.MaxBytesReader(w, req.Body, maxNoteBodyBytes))
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return noteInput{}, false
	}

	input.Title = strings.TrimSpace(input.Title)
	input.Content = strings.TrimSpace(input.Content)
	if input.Title == "" || input.Content == "" {
		writeError(w, http.StatusBadRequest, "title and content are required")
		return noteInput{}, false
	}

	return input, true
}

// noteIDFromPath extracts the note ID from a request path. It returns
// ("", true) when the path addresses the collection and (id, true) for an
// item path. It returns ("", false) when the path does not address a valid
// notes resource (e.g. a nested path such as /api/v1/notes/1/2).
func noteIDFromPath(path string) (string, bool) {
	if !strings.HasPrefix(path, notesPath) {
		return "", false
	}

	id := strings.TrimPrefix(path, notesPath)
	id = strings.Trim(id, "/")
	if strings.Contains(id, "/") {
		return "", false
	}

	return id, true
}

// writeJSON marshals v and writes it with the given status code.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	body, err := json.Marshal(v)
	if err != nil {
		log.Printf("failed to marshal response: %v", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(status)
	w.Write(body)
}

// writeError writes a JSON error response in the same shape used by the
// health endpoint: {"error": "message"}.
func writeError(w http.ResponseWriter, status int, message string) {
	type errorResponse struct {
		Error string `json:"error"`
	}

	body, err := json.Marshal(errorResponse{Error: message})
	if err != nil {
		log.Printf("failed to marshal error response: %v", err)
		http.Error(w, "internal server error", status)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(body)
}

// methodNotAllowed writes a 405 response listing the allowed methods.
func methodNotAllowed(w http.ResponseWriter, allowed ...string) {
	w.Header().Set("Allow", strings.Join(allowed, ", "))
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}
