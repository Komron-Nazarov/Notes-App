package main

import (
    "log"
    "net/http"
    "notes_app/notes_app/internal/database"
    "notes_app/notes_app/internal/router"
    
)

func main() {

    database.Connect()


    r := router.SetupRouter()

    log.Println("Сервер запущен на http://localhost:8080")
    if err := http.ListenAndServe(":9090", r); err != nil {
        log.Fatal("Ошибка запуска сервера:", err)
    }
}
