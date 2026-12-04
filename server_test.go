package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestReadNotes(t *testing.T) {

	server := &NoteServer{}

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
		var got *Note
		json.NewDecoder(body).Decode(&got)

		want := &Note{
			Title:       "buy groceries",
			Description: "remember to buy groceries",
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
