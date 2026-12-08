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
	UpdateNote(id int, note *Note)
	DeleteNote(id int)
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

	switch r.Method {
	case http.MethodGet:
		n.retrieveNote(w, r)
	case http.MethodPost:
		n.writeNote(w, r)
	case http.MethodPut:
		n.updateNote(w, r)
	case http.MethodDelete:
		n.deleteNote(r)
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

func (n *NoteServer) retrieveNote(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/note/read/")
	index, _ := strconv.Atoi(id)
	note := n.store.GetNote(index)

	json.NewEncoder(w).Encode(note)
}

func (n *NoteServer) writeNote(w http.ResponseWriter, r *http.Request) {
	body := r.Body
	note := n.bodyExtractor(body)
	if note == nil {
		http.Error(w, "missing fields", http.StatusBadRequest)
		return
	}
	n.store.CreateNote(note.Title, note.Description)
	w.WriteHeader(http.StatusCreated)
}

func (n *NoteServer) updateNote(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/note/update/"))
	body := r.Body
	note := n.bodyExtractor(body)
	if note == nil {
		http.Error(w, "missing fields", http.StatusBadRequest)
		return
	}
	n.store.UpdateNote(id, note)
	w.WriteHeader(http.StatusAccepted)

}

func (n *NoteServer) deleteNote(r *http.Request) {
	id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/note/delete/"))
	n.store.DeleteNote(id)
}
