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
