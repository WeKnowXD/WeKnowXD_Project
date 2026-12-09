// Package main is the entry point for the WeKnowXD server.
package main

import (
	"log"
	"net/http"

	"github.com/WeKnowXD/WeKnowXD_Project/internal/auth"
	"github.com/WeKnowXD/WeKnowXD_Project/internal/config"
	"github.com/WeKnowXD/WeKnowXD_Project/internal/database"
	apphttp "github.com/WeKnowXD/WeKnowXD_Project/internal/http"
	"github.com/WeKnowXD/WeKnowXD_Project/internal/logging"
)

func main() {
	config.Load()
	logging.Init(config.LogPath())
	auth.Init()
	database.Init(config.DSN())
	mux := http.NewServeMux()
	apphttp.Router(mux)
	if err := http.ListenAndServe(config.Addr(), mux); err != nil {
		log.Fatal(err)
	}
}
