package db

import (
	"database/sql"
	"errors"
	"time"

	"polymove/laposte/config"
)

func ConnectDatabase(cfg config.DatabaseConfig) (*sql.DB, error) {
	database, err := sql.Open("postgres", cfg.DSN())
	if err != nil {
		return nil, err
	}

	if err := waitForDatabase(database); err != nil {
		database.Close()
		return nil, err
	}

	return database, nil
}

func waitForDatabase(database *sql.DB) error {
	deadline := time.Now().Add(config.DBWaitTimeout)
	for time.Now().Before(deadline) {
		if err := database.Ping(); err == nil {
			return nil
		}
		time.Sleep(config.DBWaitInterval)
	}
	return errors.New("timeout waiting for database")
}
