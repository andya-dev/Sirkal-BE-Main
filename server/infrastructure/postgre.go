// app/infrastructure/postgres.go
package infrastructure

import (
	"database/sql"
	"time"

	_ "github.com/lib/pq"
)

func NewPostgres(url string) (*sql.DB, error) {
	db, err := sql.Open("postgres", url)
	if err != nil {
		return nil, err
	}

	// Pool tuning (very important)
	db.SetMaxOpenConns(25)                  // max open connections
	db.SetMaxIdleConns(10)                  // idle connections kept
	db.SetConnMaxLifetime(30 * time.Minute) // recycle connections
	db.SetConnMaxIdleTime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
