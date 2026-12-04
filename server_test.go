package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

type StubNoteStore struct {
}

func (s *StubNoteStore) GetNote(id string) *Note {
	switch id {
	case "1":
		return &Note{
			Title:       "buy groceries",
			Description: "remember to buy groceries",
		}
	case "2":
		return &Note{
			Title:       "repair the pc",
			Description: "remember to repair the pc",
		}
	}
	return nil
}

func TestReadNotes(t *testing.T) {

	server := &NoteServer{&StubNoteStore{}}

	t.Run("get 200 response", func(t *testing.T) {
		request := newGetRequest(1)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		got := response.Code
		want := http.StatusOK

		if got != want {
			t.Errorf("got %d want %d", got, want)
		}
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
}

func TestWriteNotes(t *testing.T) {
	server := &NoteServer{&StubNoteStore{}}
	t.Run("status code 201 created when post", func(t *testing.T) {
		request, _ := http.NewRequest(http.MethodPost, "/note/create/", nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		got := response.Code
		want := http.StatusCreated

		if got != want {
			t.Errorf("got %d want %d", got, want)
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

func assertCorrectNote(t testing.TB, body io.Reader, want *Note) {
	t.Helper()
	var got *Note
	json.NewDecoder(body).Decode(&got)

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
