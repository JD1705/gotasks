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

	rows, err := db.Query("SELECT title, description FROM notes WHERE id == ?", id)
	if err != nil {
		logger.Fatalf("An error had occurred during the query: %v", err)
	}
	defer rows.Close()

	var title string
	var description string

	for rows.Next() {
		err := rows.Scan(&title, &description)
		if err != nil {
			logger.Fatalf("Couldnt read the current rows: %v", err)
		}
	}

	note := &Note{Title: title, Description: description}
	return note
}

func (d *DatabaseNoteStore) CreateNote(title, description string) {
	db, _ := sql.Open("sqlite", d.File)
	defer db.Close()

	db.Exec("CREATE TABLE IF NOT EXISTS notes (id INTEGER PRIMARY KEY, title TEXT, description TEXT)")
	result, err := db.Exec("INSERT INTO notes (title, description) VALUES (?, ?)", title, description)
	if err != nil {
		logger.Fatalf("An error occurred during the insertion: %v", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		logger.Fatal("Error: No rows were affected during this transaction")
	}
}

func (d *DatabaseNoteStore) UpdateNote(id int, note *Note) {
	db, _ := sql.Open("sqlite", d.File)
	defer db.Close()

	var result sql.Result
	var err error
	if note.Description != "" && note.Title != "" {
		result, err = db.Exec("UPDATE notes SET title = ?, description = ? WHERE id == ?", note.Title, note.Description, id)
	}

	if note.Description != "" && note.Title == "" {
		result, err = db.Exec("UPDATE notes SET description = ? WHERE id == ?", note.Description, id)
	}

	if note.Description == "" && note.Title != "" {
		result, err = db.Exec("UPDATE notes SET title = ? WHERE id == ?", note.Title, id)
	}

	if err != nil {
		logger.Fatalf("An error occurred durint the update: %v", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		logger.Fatal("Error: No rows were affected during this transaction")
	}

}

func (d *DatabaseNoteStore) DeleteNote(id int) {
	db, _ := sql.Open("sqlite", d.File)
	defer db.Close()

	result, err := db.Exec("DELETE FROM notes WHERE id == ?", id)
	if err != nil {
		logger.Fatalf("An error occurred durint the update: %v", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		logger.Fatal("Error: Couldnt delete the row")
	}
}

func (d *DatabaseNoteStore) ListNotes(limit, offset int) []NoteWithID {
	db, _ := sql.Open("sqlite", d.File)
	defer db.Close()

	rows, err := db.Query("SELECT * FROM notes ORDER BY id ASC LIMIT ? OFFSET ?", limit, offset)
	if err != nil {
		logger.Fatalf("An error had occurred during the query: %v", err)
	}
	defer rows.Close()

	var notes []NoteWithID
	for rows.Next() {
		var id int
		var title string
		var description string
		err := rows.Scan(&id, &title, &description)
		if err != nil {
			logger.Fatalf("Couldnt read the current rows: %v", err)
		}
		note := NoteWithID{
			ID:          id,
			Title:       title,
			Description: description,
		}
		notes = append(notes, note)

	}
	return notes

}
