package controllers

import (
	"sort"
	"strconv"
	"sync"
	"time"
)

// Note represents a single note stored in memory.
type Note struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// NoteStore is a concurrency-safe in-memory store for notes.
// All exported methods are safe for concurrent use.
type NoteStore struct {
	mu     sync.RWMutex
	notes  map[string]Note
	nextID int
}

// NewNoteStore returns an initialized, empty NoteStore.
func NewNoteStore() *NoteStore {
	return &NoteStore{
		notes:  make(map[string]Note),
		nextID: 1,
	}
}

// Create stores a new note, assigning it a unique sequential ID and
// setting both creation and update timestamps.
func (s *NoteStore) Create(title, content string) Note {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	note := Note{
		ID:        strconv.Itoa(s.nextID),
		Title:     title,
		Content:   content,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.notes[note.ID] = note
	s.nextID++

	return note
}

// List returns all notes sorted by ID for deterministic output.
func (s *NoteStore) List() []Note {
	s.mu.RLock()
	defer s.mu.RUnlock()

	notes := make([]Note, 0, len(s.notes))
	for _, note := range s.notes {
		notes = append(notes, note)
	}
	sort.Slice(notes, func(i, j int) bool {
		return noteSortKey(notes[i].ID) < noteSortKey(notes[j].ID)
	})

	return notes
}

// Get returns the note with the given ID and whether it exists.
func (s *NoteStore) Get(id string) (Note, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	note, ok := s.notes[id]
	return note, ok
}

// Update replaces the title and content of an existing note, bumping its
// updatedAt timestamp while preserving createdAt. It reports whether the
// note existed.
func (s *NoteStore) Update(id, title, content string) (Note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	note, ok := s.notes[id]
	if !ok {
		return Note{}, false
	}

	note.Title = title
	note.Content = content
	note.UpdatedAt = time.Now().UTC()
	s.notes[id] = note

	return note, true
}

// Delete removes the note with the given ID and reports whether it existed.
func (s *NoteStore) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.notes[id]; !ok {
		return false
	}
	delete(s.notes, id)

	return true
}

// noteSortKey converts a sequential string ID to an integer so that
// list ordering is numeric ("2" before "10") rather than lexicographic.
func noteSortKey(id string) int {
	key := 0
	for i := 0; i < len(id); i++ {
		c := id[i]
		if c < '0' || c > '9' {
			return 0
		}
		key = key*10 + int(c-'0')
	}
	return key
}
