package main

import (
	"encoding/json"
	"net/http"
)

type NoteServer struct {
}

type Note struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

func (n *NoteServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	note := &Note{
		Title:       "buy groceries",
		Description: "remember to buy groceries",
	}

	json.NewEncoder(w).Encode(note)
}
