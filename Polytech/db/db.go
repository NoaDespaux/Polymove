package db

import (
	"database/sql"
	"errors"
	"time"

	"polymove/polytech/config"
)

func ConnectDatabase(cfg config.DatabaseConfig) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.DSN())
	if err != nil {
		return nil, err
	}

	if err := waitForDatabase(db); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func waitForDatabase(db *sql.DB) error {
	deadline := time.Now().Add(config.DBWaitTimeout)
	for time.Now().Before(deadline) {
		if err := db.Ping(); err == nil {
			return nil
		}
		time.Sleep(config.DBWaitInterval)
	}
	return errors.New("timeout waiting for database")
}
