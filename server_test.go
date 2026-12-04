package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReadNotes(t *testing.T) {

	server := &NoteServer{}

	t.Run("get 200 response", func(t *testing.T) {
		request, _ := http.NewRequest(http.MethodGet, "/note/read/1", nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		got := response.Code
		want := http.StatusOK

		if got != want {
			t.Errorf("got %d want %d", got, want)
		}
	})
	t.Run("get hello world in the response", func(t *testing.T) {
		request, _ := http.NewRequest(http.MethodGet, "/note/read/1", nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		got := response.Body.String()
		want := "hello world"

		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}

	})
}
