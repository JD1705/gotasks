package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type NoteStore interface {
	GetNote(id int) *Note
	CreateNote(title, description string)
}

type NoteServer struct {
	store NoteStore
}

type Note struct {
	ID          int    `json:"id,omitempty"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (n *NoteServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodPost {
		var note *Note
		body := r.Body
		if body == nil {
			http.Error(w, "missing fields", http.StatusBadRequest)
			return
		}
		json.NewDecoder(body).Decode(&note)
		if note.Title == "" || note.Description == "" || note.ID == 0 {
			http.Error(w, "missing fields", http.StatusBadRequest)
			return
		}
		n.store.CreateNote(note.Title, note.Description)
		w.WriteHeader(http.StatusCreated)

	}

	if r.Method == http.MethodGet {
		id := strings.TrimPrefix(r.URL.Path, "/note/read/")
		index, _ := strconv.Atoi(id)
		note := n.store.GetNote(index)

		json.NewEncoder(w).Encode(note)
	}
}
