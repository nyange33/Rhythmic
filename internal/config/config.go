package config

import "os"

func DatabaseURL() string {
	if value := os.Getenv("DATABASE_URL"); value != "" {
		return value
	}
	return "postgres://postgres:postgres@127.0.0.1:5433/rhythmic?sslmode=disable"
}
