package main

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

type DatabaseNoteStore struct {
	File string
}

func (d *DatabaseNoteStore) GetNote(id int) *Note {
	db, _ := sql.Open("sqlite", d.File)
	defer db.Close()

	logger.Printf("id: %d\n", id)
	rows, _ := db.Query("SELECT title, description FROM notes WHERE id == ?", id)
	defer rows.Close()

	var title string
	var description string

	for rows.Next() {
		rows.Scan(&title, &description)
	}

	note := &Note{Title: title, Description: description}
	logger.Printf("title: %s | description: %s", title, description)
	return note
}

func (d *DatabaseNoteStore) CreateNote(title, description string) {
	db, _ := sql.Open("sqlite", d.File)
	defer db.Close()

	db.Exec("CREATE TABLE IF NOT EXISTS notes (id INTEGER PRIMARY KEY, title TEXT, description TEXT)")
	result, _ := db.Exec("INSERT INTO notes (title, description) VALUES (?, ?)", title, description)

	id, _ := result.LastInsertId()
	logger.Printf("last id: %d\n", id)

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		logger.Fatal("no rows where writen")
	}
}

func (d *DatabaseNoteStore) UpdateNote(id int, note *Note) {
}

func (d *DatabaseNoteStore) DeleteNote(id int) {

}
