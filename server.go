package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type NoteStore interface {
	GetNote(id int) *Note
	CreateNote(title, description string)
	UpdateNote(note *Note)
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

	if r.Method == http.MethodPut {
		body := r.Body
		note := n.bodyExtractor(body)
		if note == nil {
			http.Error(w, "missing fields", http.StatusBadRequest)
			return
		}
		n.store.UpdateNote(note)
		w.WriteHeader(http.StatusAccepted)

	}

	if r.Method == http.MethodPost {
		body := r.Body
		note := n.bodyExtractor(body)
		if note == nil {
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

func (n *NoteServer) bodyExtractor(body io.ReadCloser) *Note {
	var note *Note
	if body != nil {
		json.NewDecoder(body).Decode(&note)
		if note.Title == "" || note.Description == "" || note.ID == 0 {
			return nil
		}

		return note
	}
	return nil
}
