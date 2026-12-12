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
	"github.com/WeKnowXD/WeKnowXD_Project/internal/metrics"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	config.Load()
	logging.Init(config.LogPath())
	auth.Init()
	database.Init(config.DSN())

	// Separate metrics server on its own port (only for Prometheus)
	go func() {
		m := http.NewServeMux()
		m.Handle("/metrics", promhttp.Handler())
		log.Fatal(http.ListenAndServe(":2112", m))
	}()

	mux := http.NewServeMux()
	apphttp.Router(mux)
	if err := http.ListenAndServe(config.Addr(), metrics.Middleware(mux)); err != nil {
		log.Fatal(err)
	}
}