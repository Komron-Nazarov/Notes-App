package router

import (
    "net/http"
    "notes_app/notes_app/internal/notes"
)

func SetupRouter() *http.ServeMux {
    mux := http.NewServeMux()
    mux.HandleFunc("/notes", notes.HandleNotesCRUD)
    mux.HandleFunc("/notes/", notes.HandleNotesCRUD)

    return mux
}
