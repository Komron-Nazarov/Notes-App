package database

import (
    "database/sql"
    "fmt"
    "log"

    _ "github.com/lib/pq"
    "notes_app/notes_app/internal/config"
)


var DB *sql.DB

func Connect() {
    var err error
    connStr := fmt.Sprintf(
        "host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
        config.DBHost, config.DBPort, config.DBUser, config.DBPassword, config.DBName,
    )

    DB, err = sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal("Ошибка подключения к БД:", err)
    }

    err = DB.Ping()
    if err != nil {
        log.Fatal("Не удалось подключиться к БД:", err)
    }

    log.Println("Подключение к БД успешно")
}
