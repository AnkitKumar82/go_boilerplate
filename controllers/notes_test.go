package controllers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// newNotesMux returns a fully wired mux with a fresh notes store, mirroring
// how the application registers routes in main.go.
func newNotesMux() *http.ServeMux {
	mux := http.NewServeMux()
	InitialzeControllers(mux)
	return mux
}

// doNotesRequest issues a request against the given handler and returns the
// recorder along with the decoded response body.
func doNotesRequest(t *testing.T, handler http.Handler, method, path, body string) (*httptest.ResponseRecorder, []byte) {
	t.Helper()

	// A real net/http server always delivers a non-nil request body (at
	// minimum an empty one), so mirror that here instead of passing a nil
	// body, which http.NewRequest leaves as a nil interface.
	reader := strings.NewReader(body)

	req, err := http.NewRequest(method, path, reader)
	if err != nil {
		t.Fatalf("failed to build request: %v", err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	responseBody, err := io.ReadAll(rr.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}

	return rr, responseBody
}

// decodeNote decodes a JSON response body into a Note.
func decodeNote(t *testing.T, body []byte) Note {
	t.Helper()

	var note Note
	if err := json.Unmarshal(body, &note); err != nil {
		t.Fatalf("failed to decode note from body %q: %v", string(body), err)
	}
	return note
}

// decodeNotes decodes a JSON response body into a slice of notes.
func decodeNotes(t *testing.T, body []byte) []Note {
	t.Helper()

	var notes []Note
	if err := json.Unmarshal(body, &notes); err != nil {
		t.Fatalf("failed to decode notes from body %q: %v", string(body), err)
	}
	return notes
}

func TestNotesCRUDLifecycle(t *testing.T) {
	mux := newNotesMux()

	// Create two notes.
	rr, body := doNotesRequest(t, mux, http.MethodPost, "/api/v1/notes",
		`{"title":"My first note","content":"This is a sample note."}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/notes returned status %d, want %d (body: %s)",
			rr.Code, http.StatusCreated, string(body))
	}

	created := decodeNote(t, body)
	if created.ID != "1" {
		t.Errorf("first note ID: got %q, want %q", created.ID, "1")
	}
	if created.Title != "My first note" {
		t.Errorf("first note title: got %q, want %q", created.Title, "My first note")
	}
	if created.Content != "This is a sample note." {
		t.Errorf("first note content: got %q, want %q", created.Content, "This is a sample note.")
	}
	if created.CreatedAt.IsZero() {
		t.Error("first note createdAt is zero, want a timestamp")
	}
	if created.UpdatedAt.IsZero() {
		t.Error("first note updatedAt is zero, want a timestamp")
	}

	rr, body = doNotesRequest(t, mux, http.MethodPost, "/api/v1/notes",
		`{"title":"Second note","content":"More content."}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("second POST returned status %d, want %d", rr.Code, http.StatusCreated)
	}
	second := decodeNote(t, body)
	if second.ID != "2" {
		t.Errorf("second note ID: got %q, want %q", second.ID, "2")
	}

	// List returns both notes.
	rr, body = doNotesRequest(t, mux, http.MethodGet, "/api/v1/notes", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/notes returned status %d, want %d", rr.Code, http.StatusOK)
	}
	notes := decodeNotes(t, body)
	if len(notes) != 2 {
		t.Fatalf("GET /api/v1/notes returned %d notes, want 2", len(notes))
	}
	if notes[0].ID != "1" || notes[1].ID != "2" {
		t.Errorf("list order: got IDs [%s %s], want [1 2]", notes[0].ID, notes[1].ID)
	}

	// Get by ID.
	rr, body = doNotesRequest(t, mux, http.MethodGet, "/api/v1/notes/1", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/notes/1 returned status %d, want %d", rr.Code, http.StatusOK)
	}
	fetched := decodeNote(t, body)
	if fetched.ID != "1" || fetched.Title != "My first note" {
		t.Errorf("fetched note mismatch: got %+v", fetched)
	}

	// Update bumps updatedAt but preserves createdAt.
	rr, body = doNotesRequest(t, mux, http.MethodPut, "/api/v1/notes/1",
		`{"title":"Updated note","content":"Updated content."}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("PUT /api/v1/notes/1 returned status %d, want %d", rr.Code, http.StatusOK)
	}
	updated := decodeNote(t, body)
	if updated.ID != "1" {
		t.Errorf("updated note ID: got %q, want %q", updated.ID, "1")
	}
	if updated.Title != "Updated note" || updated.Content != "Updated content." {
		t.Errorf("updated note fields mismatch: got %+v", updated)
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Errorf("update changed createdAt: got %v, want %v", updated.CreatedAt, created.CreatedAt)
	}
	if updated.UpdatedAt.Before(updated.CreatedAt) {
		t.Errorf("updatedAt %v is before createdAt %v", updated.UpdatedAt, updated.CreatedAt)
	}

	// Delete returns 204 with no body.
	rr, body = doNotesRequest(t, mux, http.MethodDelete, "/api/v1/notes/1", "")
	if rr.Code != http.StatusNoContent {
		t.Fatalf("DELETE /api/v1/notes/1 returned status %d, want %d", rr.Code, http.StatusNoContent)
	}
	if len(body) != 0 {
		t.Errorf("DELETE returned body %q, want empty", string(body))
	}

	// The deleted note is gone.
	rr, _ = doNotesRequest(t, mux, http.MethodGet, "/api/v1/notes/1", "")
	if rr.Code != http.StatusNotFound {
		t.Errorf("GET after DELETE returned status %d, want %d", rr.Code, http.StatusNotFound)
	}

	rr, body = doNotesRequest(t, mux, http.MethodGet, "/api/v1/notes", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET list after DELETE returned status %d, want %d", rr.Code, http.StatusOK)
	}
	notes = decodeNotes(t, body)
	if len(notes) != 1 || notes[0].ID != "2" {
		t.Errorf("list after DELETE: got %+v, want only note 2", notes)
	}
}

func TestNotesListEmptyReturnsArray(t *testing.T) {
	mux := newNotesMux()

	rr, body := doNotesRequest(t, mux, http.MethodGet, "/api/v1/notes", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/notes returned status %d, want %d", rr.Code, http.StatusOK)
	}
	if strings.TrimSpace(string(body)) != "[]" {
		t.Errorf("empty list body: got %q, want %q", string(body), "[]")
	}
}

func TestNotesCreateValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "malformed JSON", body: `{"title":`},
		{name: "empty body", body: ``},
		{name: "missing title", body: `{"content":"only content"}`},
		{name: "missing content", body: `{"title":"only title"}`},
		{name: "empty title", body: `{"title":"","content":"content"}`},
		{name: "empty content", body: `{"title":"title","content":""}`},
		{name: "whitespace-only title", body: `{"title":"   ","content":"content"}`},
		{name: "whitespace-only content", body: `{"title":"title","content":"\t"}`},
		{name: "non-object JSON", body: `[1,2,3]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := newNotesMux()

			rr, body := doNotesRequest(t, mux, http.MethodPost, "/api/v1/notes", tt.body)
			if rr.Code != http.StatusBadRequest {
				t.Fatalf("POST with %s returned status %d, want %d (body: %s)",
					tt.name, rr.Code, http.StatusBadRequest, string(body))
			}

			var errBody struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(body, &errBody); err != nil {
				t.Fatalf("error body %q is not valid JSON: %v", string(body), err)
			}
			if errBody.Error == "" {
				t.Errorf("error body has empty error message: %q", string(body))
			}

			// No note should have been stored.
			rr, body = doNotesRequest(t, mux, http.MethodGet, "/api/v1/notes", "")
			if rr.Code != http.StatusOK {
				t.Fatalf("list after invalid POST returned status %d, want %d", rr.Code, http.StatusOK)
			}
			if notes := decodeNotes(t, body); len(notes) != 0 {
				t.Errorf("invalid POST stored %d notes, want 0", len(notes))
			}
		})
	}
}

func TestNotesUpdateValidation(t *testing.T) {
	mux := newNotesMux()

	rr, body := doNotesRequest(t, mux, http.MethodPost, "/api/v1/notes",
		`{"title":"title","content":"content"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("seed POST returned status %d, want %d", rr.Code, http.StatusCreated)
	}
	id := decodeNote(t, body).ID

	// Invalid body on an existing note still returns 400.
	rr, _ = doNotesRequest(t, mux, http.MethodPut, "/api/v1/notes/"+id, `{"title":""}`)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("PUT with empty title returned status %d, want %d", rr.Code, http.StatusBadRequest)
	}

	// The note is unchanged after the failed update.
	rr, body = doNotesRequest(t, mux, http.MethodGet, "/api/v1/notes/"+id, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET after failed PUT returned status %d, want %d", rr.Code, http.StatusOK)
	}
	note := decodeNote(t, body)
	if note.Title != "title" || note.Content != "content" {
		t.Errorf("note changed after failed PUT: got %+v", note)
	}
}

func TestNotesMissingRecords(t *testing.T) {
	mux := newNotesMux()

	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{name: "GET unknown note", method: http.MethodGet, path: "/api/v1/notes/999"},
		{name: "PUT unknown note", method: http.MethodPut, path: "/api/v1/notes/999", body: `{"title":"t","content":"c"}`},
		{name: "DELETE unknown note", method: http.MethodDelete, path: "/api/v1/notes/999"},
		{name: "GET nested path", method: http.MethodGet, path: "/api/v1/notes/1/2"},
		{name: "DELETE nested path", method: http.MethodDelete, path: "/api/v1/notes/1/2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr, body := doNotesRequest(t, mux, tt.method, tt.path, tt.body)
			if rr.Code != http.StatusNotFound {
				t.Fatalf("%s %s returned status %d, want %d (body: %s)",
					tt.method, tt.path, rr.Code, http.StatusNotFound, string(body))
			}

			var errBody struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(body, &errBody); err != nil {
				t.Fatalf("error body %q is not valid JSON: %v", string(body), err)
			}
			if errBody.Error == "" {
				t.Errorf("error body has empty error message: %q", string(body))
			}
		})
	}
}

func TestNotesMethodNotAllowed(t *testing.T) {
	tests := []struct {
		name          string
		method        string
		path          string
		expectedAllow []string
	}{
		{name: "DELETE collection", method: http.MethodDelete, path: "/api/v1/notes", expectedAllow: []string{http.MethodGet, http.MethodPost}},
		{name: "PUT collection", method: http.MethodPut, path: "/api/v1/notes", expectedAllow: []string{http.MethodGet, http.MethodPost}},
		{name: "PATCH collection", method: http.MethodPatch, path: "/api/v1/notes", expectedAllow: []string{http.MethodGet, http.MethodPost}},
		{name: "POST item", method: http.MethodPost, path: "/api/v1/notes/1", expectedAllow: []string{http.MethodGet, http.MethodPut, http.MethodDelete}},
		{name: "PATCH item", method: http.MethodPatch, path: "/api/v1/notes/1", expectedAllow: []string{http.MethodGet, http.MethodPut, http.MethodDelete}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := newNotesMux()

			rr, body := doNotesRequest(t, mux, tt.method, tt.path, `{"title":"t","content":"c"}`)
			if rr.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s returned status %d, want %d (body: %s)",
					tt.method, tt.path, rr.Code, http.StatusMethodNotAllowed, string(body))
			}

			allow := rr.Header().Get("Allow")
			if allow == "" {
				t.Fatalf("%s %s response is missing the Allow header", tt.method, tt.path)
			}
			allowed := strings.Split(allow, ", ")
			if len(allowed) != len(tt.expectedAllow) {
				t.Fatalf("Allow header: got %q, want %v", allow, tt.expectedAllow)
			}
			for i, want := range tt.expectedAllow {
				if allowed[i] != want {
					t.Errorf("Allow header: got %q, want %v", allow, tt.expectedAllow)
					break
				}
			}
		})
	}
}

func TestNotesUniqueSequentialIDs(t *testing.T) {
	mux := newNotesMux()

	const count = 12
	seen := make(map[string]bool, count)
	for i := 1; i <= count; i++ {
		rr, body := doNotesRequest(t, mux, http.MethodPost, "/api/v1/notes",
			fmt.Sprintf(`{"title":"note %d","content":"content %d"}`, i, i))
		if rr.Code != http.StatusCreated {
			t.Fatalf("POST #%d returned status %d, want %d", i, rr.Code, http.StatusCreated)
		}
		id := decodeNote(t, body).ID
		if id != fmt.Sprintf("%d", i) {
			t.Errorf("note #%d got ID %q, want %q", i, id, fmt.Sprintf("%d", i))
		}
		if seen[id] {
			t.Errorf("duplicate ID %q assigned", id)
		}
		seen[id] = true
	}

	rr, body := doNotesRequest(t, mux, http.MethodGet, "/api/v1/notes", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("list returned status %d, want %d", rr.Code, http.StatusOK)
	}
	notes := decodeNotes(t, body)
	if len(notes) != count {
		t.Fatalf("list returned %d notes, want %d", len(notes), count)
	}
	// Ordering must be numeric, so "10" comes after "9".
	for i, note := range notes {
		if note.ID != fmt.Sprintf("%d", i+1) {
			t.Errorf("list position %d has ID %q, want %q", i, note.ID, fmt.Sprintf("%d", i+1))
		}
	}
}

func TestNotesConcurrentAccess(t *testing.T) {
	mux := newNotesMux()

	const (
		workers        = 16
		notesPerWorker = 25
	)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()

			created := make([]string, 0, notesPerWorker)
			for i := 0; i < notesPerWorker; i++ {
				rr, body := doNotesRequest(t, mux, http.MethodPost, "/api/v1/notes",
					fmt.Sprintf(`{"title":"worker %d note %d","content":"content"}`, worker, i))
				if rr.Code != http.StatusCreated {
					t.Errorf("concurrent POST returned status %d, want %d", rr.Code, http.StatusCreated)
					return
				}
				created = append(created, decodeNote(t, body).ID)
			}

			// Reads and updates against notes created by this worker.
			for _, id := range created {
				rr, body := doNotesRequest(t, mux, http.MethodGet, "/api/v1/notes/"+id, "")
				if rr.Code != http.StatusOK {
					t.Errorf("concurrent GET %s returned status %d, want %d", id, rr.Code, http.StatusOK)
					return
				}
				if note := decodeNote(t, body); note.ID != id {
					t.Errorf("concurrent GET %s returned note %+v", id, note)
					return
				}

				rr, body = doNotesRequest(t, mux, http.MethodPut, "/api/v1/notes/"+id,
					`{"title":"updated","content":"updated content"}`)
				if rr.Code != http.StatusOK {
					t.Errorf("concurrent PUT %s returned status %d, want %d", id, rr.Code, http.StatusOK)
					return
				}
			}

			// Concurrent list while other workers mutate the store.
			rr, _ := doNotesRequest(t, mux, http.MethodGet, "/api/v1/notes", "")
			if rr.Code != http.StatusOK {
				t.Errorf("concurrent list returned status %d, want %d", rr.Code, http.StatusOK)
			}
		}(w)
	}
	wg.Wait()

	// Final state: every created note exists exactly once.
	rr, body := doNotesRequest(t, mux, http.MethodGet, "/api/v1/notes", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("final list returned status %d, want %d", rr.Code, http.StatusOK)
	}
	notes := decodeNotes(t, body)
	if len(notes) != workers*notesPerWorker {
		t.Fatalf("final list has %d notes, want %d", len(notes), workers*notesPerWorker)
	}

	seen := make(map[string]bool, len(notes))
	for _, note := range notes {
		if seen[note.ID] {
			t.Errorf("duplicate ID %q in final list", note.ID)
		}
		seen[note.ID] = true
		if note.Title != "updated" {
			t.Errorf("note %s title: got %q, want %q", note.ID, note.Title, "updated")
		}
	}
}

func TestNotesStoreConcurrentAccess(t *testing.T) {
	store := NewNoteStore()

	const (
		workers        = 8
		notesPerWorker = 50
	)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()

			for i := 0; i < notesPerWorker; i++ {
				note := store.Create("title", "content")
				if _, ok := store.Get(note.ID); !ok {
					t.Errorf("Get %s after Create failed", note.ID)
					return
				}
				if _, ok := store.Update(note.ID, "new title", "new content"); !ok {
					t.Errorf("Update %s after Create failed", note.ID)
					return
				}
				store.List()
			}
		}(w)
	}
	wg.Wait()

	if got := len(store.List()); got != workers*notesPerWorker {
		t.Errorf("store has %d notes, want %d", got, workers*notesPerWorker)
	}
	if _, ok := store.Get("does-not-exist"); ok {
		t.Error("Get of unknown ID returned ok=true")
	}
	if _, ok := store.Update("does-not-exist", "t", "c"); ok {
		t.Error("Update of unknown ID returned ok=true")
	}
	if store.Delete("does-not-exist") {
		t.Error("Delete of unknown ID returned true")
	}
}

func TestNotesRouteRegistered(t *testing.T) {
	mux := newNotesMux()

	// Full routing stack: middleware must run and set headers.
	rr, body := doNotesRequest(t, mux, http.MethodPost, "/api/v1/notes",
		`{"title":"routed","content":"routed content"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("routed POST returned status %d, want %d", rr.Code, http.StatusCreated)
	}
	if contentType := rr.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("routed POST Content-Type: got %q, want %q", contentType, "application/json")
	}
	if rr.Header().Get(RequestIDHeader) == "" {
		t.Errorf("routed POST response is missing the %s header", RequestIDHeader)
	}
	if note := decodeNote(t, body); note.ID != "1" {
		t.Errorf("routed POST note ID: got %q, want %q", note.ID, "1")
	}

	// The health route still works alongside the notes routes.
	rr, body = doNotesRequest(t, mux, http.MethodGet, "/health", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /health returned status %d, want %d", rr.Code, http.StatusOK)
	}
	if strings.TrimSpace(string(body)) != `{"status":"ok"}` {
		t.Errorf("GET /health body: got %q, want %q", string(body), `{"status":"ok"}`)
	}
}

func TestNotesStoreIsolatedPerMux(t *testing.T) {
	first := newNotesMux()
	second := newNotesMux()

	rr, body := doNotesRequest(t, first, http.MethodPost, "/api/v1/notes",
		`{"title":"only in first","content":"content"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("first mux POST returned status %d, want %d", rr.Code, http.StatusCreated)
	}
	_ = body

	rr, body = doNotesRequest(t, second, http.MethodGet, "/api/v1/notes", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("second mux list returned status %d, want %d", rr.Code, http.StatusOK)
	}
	if notes := decodeNotes(t, body); len(notes) != 0 {
		t.Errorf("second mux list has %d notes, want 0 (stores must be isolated)", len(notes))
	}
}
