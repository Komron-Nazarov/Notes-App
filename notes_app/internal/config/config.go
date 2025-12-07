package config

import "os"

var (
    DBUser     = getEnv("DB_USER", "postgres")
    DBPassword = getEnv("DB_PASSWORD", "komron9456")
    DBName     = getEnv("DB_NAME", "notes_db")
    DBHost     = getEnv("DB_HOST", "localhost")
    DBPort     = getEnv("DB_PORT", "5432")
)


func getEnv(key, defaultValue string) string {
    value := os.Getenv(key)
    if value == "" {
        return defaultValue
    }
    return value
}
