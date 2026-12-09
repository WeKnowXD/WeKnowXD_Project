// Package database manages the PostgreSQL connection.
package database

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq" // registers the postgres driver
)

// DB is the global database connection.
var DB *sql.DB

// Init opens and verifies the PostgreSQL connection.
func Init(dsn string) {
	var err error
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	if err = DB.Ping(); err != nil {
		log.Fatal(err)
	}
}
