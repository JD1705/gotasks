package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReadNotes(t *testing.T) {

	t.Run("get 200 response", func(t *testing.T) {
		request, _ := http.NewRequest(http.MethodGet, "/note/read/", nil)
		response := httptest.NewRecorder()

		server := &NoteServer{}
		server.ServeHTTP(response, request)

		got := response.Code
		want := http.StatusOK

		if got != want {
			t.Errorf("got %d want %d", got, want)
		}
	})
}
