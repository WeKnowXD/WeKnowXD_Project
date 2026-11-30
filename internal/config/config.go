// Package config loads application configuration from environment variables.
package config

import (
	"log"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

// Load reads .env into the process environment.
func Load() {
	path := ".env"
	if root, ok := projectRoot(); ok {
		path = filepath.Join(root, ".env")
	}
	if err := godotenv.Load(path); err != nil {
		log.Println("No .env file found, using normal env variables")
	}
}

// Addr returns the address the server should listen on.
func Addr() string {
	if port := os.Getenv("PORT"); port != "" {
		return ":" + port
	}
	return ":8080"
}

// DSN returns the PostgreSQL data source name.
func DSN() string {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN environment variable is not set")
	}
	return dsn
}

// LogPath returns the path to the application log file.
func LogPath() string {
	if path := os.Getenv("LOG_PATH"); path != "" {
		return path
	}
	if root, ok := projectRoot(); ok {
		return filepath.Join(root, "logs", "app.log")
	}
	return filepath.Join("logs", "app.log")
}

func projectRoot() (string, bool) {
	dir, err := os.Getwd()
	if err != nil {
		return "", false
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}
