package notes

import (
    "notes_app/notes_app/internal/database"
    "time"
)

func CreateNoteInDB(note *Note) error {
    note.CreatedAt = time.Now()
    _, err := database.DB.Exec(
        "INSERT INTO notes (title, content, created_at) VALUES ($1, $2, $3)",
        note.Title, note.Content, note.CreatedAt,
    )
    return err
}

func GetAllNotesFromDB() ([]Note, error) {
    rows, err := database.DB.Query("SELECT id, title, content, created_at FROM notes")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var notes []Note 
    for rows.Next() {
        var n Note
        if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt); err != nil {
            return nil, err
        }
        notes = append(notes, n)
    }
    return notes, nil
}

func GetNoteByIDFromDB(id string) (*Note, error) {
    var n Note

    query := "SELECT id, title, content, created_at FROM notes WHERE id=$1"

    err := database.DB.QueryRow(query, id).Scan(
        &n.ID, &n.Title, &n.Content, &n.CreatedAt,
    )

    if err != nil {
        return nil, err
    }

    return &n, nil
}

func UpdateNoteInDB(note *Note) error {
    query := `
        UPDATE notes
        SET title = $1,
            content = $2
        WHERE id = $3
    `

    _, err := database.DB.Exec(query, note.Title, note.Content, note.ID)
    return err
}

func DeleteNoteInDB(id string) error {
    query := "DELETE FROM notes WHERE id=$1"

    _, err := database.DB.Exec(query, id)
    return err
}

