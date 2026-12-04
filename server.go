package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

type NoteStore interface {
	GetNote(id string) *Note
}

type NoteServer struct {
	store NoteStore
}

type Note struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

func (n *NoteServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodPost {
		w.WriteHeader(http.StatusCreated)
	}

	if r.Method == http.MethodGet {
		id := strings.TrimPrefix(r.URL.Path, "/note/read/")
		note := n.store.GetNote(id)

		json.NewEncoder(w).Encode(note)
	}
}
