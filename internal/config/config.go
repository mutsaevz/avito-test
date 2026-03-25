// Package config загружает настройки сервиса из переменных окружения с разумными значениями по умолчанию.
// Это соответствует требованию INSTRUCTIONS: compose должен подниматься без ручной конфигурации.
package config

import (
	"os"
)

// Config — параметры процесса HTTP-сервера и подключения к БД.
type Config struct {
	DatabaseURL     string
	JWTSecret       string
	HTTPAddr        string
	MigrationsPath  string
}

// Load читает переменные окружения; для локальной разработки можно опереться на дефолты docker-compose.
func Load() Config {
	return Config{
		// Формат DSN сохранён как в примере пользователя (key=value).
		DatabaseURL:    getenv("DATABASE_URL", "host=localhost user=zubajrmucaev password=280908 dbname=avito_test port=5432 sslmode=disable"),
		JWTSecret:      getenv("JWT_SECRET", "local-dev-jwt-secret-change-in-prod"),
		HTTPAddr:       getenv("HTTP_ADDR", ":8080"),
		MigrationsPath: getenv("MIGRATIONS_PATH", "./migrations"),
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
