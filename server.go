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
	ListNotes(limit, offset int) []NoteWithID
}

type NoteServer struct {
	store NoteStore
	http.Handler
}

type Note struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

type NoteWithID struct {
	ID          int    `json:"id"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

func NewNoteServer(store NoteStore) *NoteServer {
	p := new(NoteServer)
	p.store = store

	router := http.NewServeMux()
	router.Handle("GET /note/read/{id}", http.HandlerFunc(p.retrieveNote))
	router.Handle("GET /note/list", http.HandlerFunc(p.listNotes))
	router.Handle("POST /note/write", http.HandlerFunc(p.writeNote))
	router.Handle("PUT /note/update/{id}", http.HandlerFunc(p.updateNote))
	router.Handle("DELETE /note/delete/{id}", http.HandlerFunc(p.deleteNote))

	p.Handler = router

	return p
}

func (n *NoteServer) bodyExtractor(body io.ReadCloser) *Note {
	var note *Note

	if body != nil {
		err := json.NewDecoder(body).Decode(&note)
		if err != nil {
			return nil
		}
		if note.Title == "" && note.Description == "" {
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

	if note == nil {
		http.Error(w, "couldnt find the note, try another ID", http.StatusNotFound)
		return
	}

	if note.Title == "" && note.Description == "" {
		http.Error(w, "couldnt find the note, try another ID", http.StatusNotFound)
		return
	}

	w.Header().Add("content-type", "application/json")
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

func (n *NoteServer) deleteNote(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/note/delete/"))
	n.store.DeleteNote(id)
}

func (n *NoteServer) listNotes(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	if limit == 0 {
		limit = 10
	}

	if page == 0 {
		page = 1
	}

	offset := (page - 1) * limit

	notes := n.store.ListNotes(limit, offset)

	w.Header().Add("content-type", "application/json")
	json.NewEncoder(w).Encode(&notes)
}
