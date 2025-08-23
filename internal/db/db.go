package db

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"rsshub/internal/config"
)

func OpenDB(cfg config.Config) (*sql.DB, error) {
	pgURL := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.PGUser, cfg.PGPassword, cfg.PGHost, cfg.PGPort, cfg.PGDatabase,
	)
	dbConn, err := sql.Open("postgres", pgURL)
	if err != nil {
		return nil, err
	}
	dbConn.SetMaxOpenConns(10)                  // Limit to 10 open connections
	dbConn.SetMaxIdleConns(10)                  // Allow up to 10 idle connections
	dbConn.SetConnMaxLifetime(30 * time.Minute) // Recycle connections every 30 minutes

	// Minimal reconnection logic
	for i := 0; i < 3; i++ {
		if err := dbConn.Ping(); err == nil {
			return dbConn, nil
		}
		time.Sleep(time.Second * time.Duration(i+1)) // 1s, 2s, 3s
	}
	return nil, errors.New("failed to connect after 3 attempts")
}
