// Package logging sets up structured JSON logging to stdout and a log file.
package logging

import (
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
)

// Init sets up structured JSON logging to both stdout and the log file at path.
func Init(path string) {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Fatal(err)
		}
	}

	//revive:disable:unhandled-error
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	//revive:enable:unhandled-error
	if err != nil {
		log.Fatal(err)
	}

	writer := io.MultiWriter(os.Stdout, file)
	slog.SetDefault(slog.New(slog.NewJSONHandler(writer, nil)))
}
