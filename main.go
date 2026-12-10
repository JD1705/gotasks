package main

import (
	"fmt"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		logger.Println("There was no .env loaded in the system")
	}

	dbPath := getEnv("DB_PATH", "notes.db")
	portStr := getEnv("PORT", "5000")

	db := &DatabaseNoteStore{dbPath}
	server := NewNoteServer(db)
	logger.Println("server initialized")
	logger.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", portStr), server))
}
