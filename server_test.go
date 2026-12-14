package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

type StubNoteStore struct {
	id    int
	notes map[int]Note
}

func (s *StubNoteStore) GetNote(id int) *Note {
	note, ok := s.notes[id]
	if !ok {
		return nil
	}
	return &note
}

func (s *StubNoteStore) CreateNote(title, description string) {
	if s.notes == nil {
		s.notes = make(map[int]Note)
		s.notes[s.id] = Note{
			Title:       title,
			Description: description,
		}
	}
}

func (s *StubNoteStore) UpdateNote(id int, note *Note) {
	if note.Description != "" && note.Title != "" {
		s.notes[id] = Note{
			Title:       note.Title,
			Description: note.Description,
		}
	}

	if note.Description == "" && note.Title != "" {
		s.notes[id] = Note{
			Title:       note.Title,
			Description: s.notes[id].Description,
		}
	}

	if note.Description != "" && note.Title == "" {
		s.notes[id] = Note{
			Title:       s.notes[id].Title,
			Description: note.Description,
		}
	}
}

func (s *StubNoteStore) DeleteNote(id int) {
	delete(s.notes, id)
}

func (s *StubNoteStore) ListNotes(limit, offset int) []NoteWithID {
	var notes []NoteWithID
	if offset == limit {
		for i := range limit + 1 {
			i += offset
			if i <= s.id && i > offset && len(notes) < limit {
				note := NoteWithID{
					ID:          i,
					Title:       s.notes[i].Title,
					Description: s.notes[i].Description,
				}
				notes = append(notes, note)
			}
		}
	} else {
		for i := range limit + 1 {
			if i <= s.id && i > 0 {
				note := NoteWithID{
					ID:          i,
					Title:       s.notes[i].Title,
					Description: s.notes[i].Description,
				}
				notes = append(notes, note)
			}
		}
	}
	return notes
}

func TestReadNotes(t *testing.T) {

	server := NewNoteServer(&StubNoteStore{notes: map[int]Note{
		1: {"buy groceries", "remember to buy groceries"},
		2: {"repair the pc", "remember to repair the pc"},
	}})

	t.Run("get 200 response", func(t *testing.T) {
		request := newGetRequest(1)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		got := response.Code
		want := http.StatusOK

		assertStatusCode(t, got, want)
	})
	t.Run("get a note with title and description", func(t *testing.T) {
		request := newGetRequest(1)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		body := response.Body
		want := &Note{
			Title:       "buy groceries",
			Description: "remember to buy groceries",
		}

		assertCorrectNote(t, body, want)
	})
	t.Run("get a different note", func(t *testing.T) {
		request := newGetRequest(2)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		body := response.Body
		want := &Note{
			Title:       "repair the pc",
			Description: "remember to repair the pc",
		}

		assertCorrectNote(t, body, want)
	})
	t.Run("get an error if doesnt find a note", func(t *testing.T) {
		request := newGetRequest(3)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		got := response.Body.String()
		want := "couldnt find the note, try another ID\n"
		assertStatusCode(t, response.Code, http.StatusNotFound)
		assertBodyString(t, got, want)
	})
}

func TestWriteNotes(t *testing.T) {
	store := &StubNoteStore{}
	server := NewNoteServer(store)
	t.Run("write a note", func(t *testing.T) {
		body := Note{"write a song", "compose a new song"}

		out, _ := json.Marshal(body)

		request := newPostRequest(out)
		response := httptest.NewRecorder()

		store.id = 1
		server.ServeHTTP(response, request)

		got := server.store.GetNote(1)
		want := &Note{
			Title:       "write a song",
			Description: "compose a new song",
		}
		assertNote(t, got, want)

		gotStatus := response.Code
		wantStatus := http.StatusCreated
		assertStatusCode(t, gotStatus, wantStatus)

	})
	t.Run("returns an error when the body is nil", func(t *testing.T) {
		request := newPostRequest(nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		got := response.Body.String()
		want := "missing fields\n"

		gotStatus := response.Code
		wantStatus := http.StatusBadRequest
		assertStatusCode(t, gotStatus, wantStatus)
		assertBodyString(t, got, want)
	})
}

func TestUpdateNotes(t *testing.T) {
	server := NewNoteServer(&StubNoteStore{notes: map[int]Note{
		1: {"buy groceries", "remember to buy groceries"},
		2: {"repair the pc", "remember to repair the pc"},
	}})

	t.Run("update a note through the ID", func(t *testing.T) {
		body := &Note{"buy groceries", "remember to buy tomatos, potatos & onions"}
		out, _ := json.Marshal(body)

		request, _ := http.NewRequest(http.MethodPut, fmt.Sprintf("/note/update/%d", 1), bytes.NewBuffer(out))
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		got := server.store.GetNote(1)
		want := body
		assertStatusCode(t, response.Code, http.StatusAccepted)
		assertNote(t, got, want)
	})
	t.Run("update only one field", func(t *testing.T) {
		body := &Note{Description: "remember to buy tomatos, potatos & onions"}
		out, _ := json.Marshal(body)

		request, _ := http.NewRequest(http.MethodPut, fmt.Sprintf("/note/update/%d", 1), bytes.NewBuffer(out))
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		got := server.store.GetNote(1)
		want := &Note{"buy groceries", "remember to buy tomatos, potatos & onions"}
		assertStatusCode(t, response.Code, http.StatusAccepted)
		assertNote(t, got, want)
	})
}

func TestDeleteNotes(t *testing.T) {
	server := NewNoteServer(&StubNoteStore{notes: map[int]Note{
		1: {"buy groceries", "remember to buy groceries"},
		2: {"repair the pc", "remember to repair the pc"},
	}})

	t.Run("delete a note from its ID", func(t *testing.T) {
		request, _ := http.NewRequest(http.MethodDelete, "/note/delete/1", nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		assertStatusCode(t, response.Code, http.StatusOK)
		got := server.store.GetNote(1)
		if got != nil {
			t.Errorf("got %v want %v", got, nil)
		}
	})
}

func TestListNotes(t *testing.T) {
	store := &StubNoteStore{notes: map[int]Note{
		1: {"buy groceries", "remember to buy groceries"},
		2: {"repair the pc", "remember to repair the pc"},
		3: {"repair the pc", "remember to repair the pc"},
		4: {"repair the pc", "remember to repair the pc"},
		5: {"repair the pc", "remember to repair the pc"},
	}}
	server := NewNoteServer(store)

	t.Run("return a list with the notes", func(t *testing.T) {
		store.id = 5
		request, _ := http.NewRequest(http.MethodGet, "/note/list?limit=10&offset=0", nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		assertStatusCode(t, response.Code, http.StatusOK)

		var notesList []NoteWithID
		json.NewDecoder(response.Body).Decode(&notesList)

		got := notesList
		want := []NoteWithID{
			{1, "buy groceries", "remember to buy groceries"},
			{2, "repair the pc", "remember to repair the pc"},
			{3, "repair the pc", "remember to repair the pc"},
			{4, "repair the pc", "remember to repair the pc"},
			{5, "repair the pc", "remember to repair the pc"},
		}

		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v want %v", got, want)
		}
	})
	t.Run("test offset and limit", func(t *testing.T) {
		store.id = 25
		store.notes = map[int]Note{
			1:  {"buy groceries", "remember to buy groceries"},
			2:  {"repair the pc", "remember to repair the pc"},
			3:  {"repair the pc", "remember to repair the pc"},
			4:  {"repair the pc", "remember to repair the pc"},
			5:  {"repair the pc", "remember to repair the pc"},
			6:  {"repair the pc", "remember to repair the pc"},
			7:  {"repair the pc", "remember to repair the pc"},
			8:  {"repair the pc", "remember to repair the pc"},
			9:  {"repair the pc", "remember to repair the pc"},
			10: {"repair the pc", "remember to repair the pc"},
			11: {"repair the pc", "remember to repair the pc"},
			12: {"repair the pc", "remember to repair the pc"},
			13: {"repair the pc", "remember to repair the pc"},
			14: {"repair the pc", "remember to repair the pc"},
			15: {"repair the pc", "remember to repair the pc"},
			16: {"repair the pc", "remember to repair the pc"},
			17: {"repair the pc", "remember to repair the pc"},
			18: {"repair the pc", "remember to repair the pc"},
			19: {"repair the pc", "remember to repair the pc"},
			20: {"repair the pc", "remember to repair the pc"},
			21: {"repair the pc", "remember to repair the pc"},
			22: {"repair the pc", "remember to repair the pc"},
			23: {"repair the pc", "remember to repair the pc"},
			24: {"repair the pc", "remember to repair the pc"},
			25: {"repair the pc", "remember to repair the pc"},
		}
		server = NewNoteServer(store)
		request, _ := http.NewRequest(http.MethodGet, "/note/list?limit=10&offset=2", nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)
		assertStatusCode(t, response.Code, http.StatusOK)

		var notesList []NoteWithID
		json.NewDecoder(response.Body).Decode(&notesList)

		got := notesList
		want := []NoteWithID{
			{10, "repair the pc", "remember to repair the pc"},
			{11, "repair the pc", "remember to repair the pc"},
			{12, "repair the pc", "remember to repair the pc"},
			{13, "repair the pc", "remember to repair the pc"},
			{14, "repair the pc", "remember to repair the pc"},
			{15, "repair the pc", "remember to repair the pc"},
			{16, "repair the pc", "remember to repair the pc"},
			{17, "repair the pc", "remember to repair the pc"},
			{18, "repair the pc", "remember to repair the pc"},
			{19, "repair the pc", "remember to repair the pc"},
			{20, "repair the pc", "remember to repair the pc"},
		}

		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v want %v", got, want)
		}
	})
}

///////////////////////////////////////////////////////////
//
//        Test Helpers
//
///////////////////////////////////////////////////////////

func newGetRequest(id int) *http.Request {
	req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("/note/read/%d", id), nil)
	return req
}

func newPostRequest(body []byte) *http.Request {
	if body != nil {
		req, _ := http.NewRequest(http.MethodPost, "/note/write", bytes.NewBuffer(body))
		return req
	}
	req, _ := http.NewRequest(http.MethodPost, "/note/write", nil)
	return req
}

func assertCorrectNote(t testing.TB, body io.Reader, want *Note) {
	t.Helper()
	var got *Note
	json.NewDecoder(body).Decode(&got)

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func assertStatusCode(t testing.TB, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("didnt get correct status code: got %d want %d", got, want)
	}
}

func assertBodyString(t testing.TB, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func assertNote(t testing.TB, got, want *Note) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
