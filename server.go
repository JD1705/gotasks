package main

import (
	"fmt"
	"net/http"
)

type NoteServer struct {
}

func (n *NoteServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "hello world")
}
