package database

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

// Connect opens a PostgreSQL connection pool, retrying until the database is
// reachable (useful while the DB container is still starting).
func Connect(dsn string, log *logrus.Logger) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	var lastErr error
	for i := 0; i < 30; i++ {
		if err := db.Ping(); err == nil {
			return db, nil
		} else {
			lastErr = err
			log.WithError(err).Warn("database not ready, retrying in 2s")
			time.Sleep(2 * time.Second)
		}
	}
	return nil, fmt.Errorf("database unreachable: %w", lastErr)
}

// RunMigrations executes the SQL migration file. The file is idempotent so it
// can safely run on every startup.
func RunMigrations(db *sql.DB, path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read migration file: %w", err)
	}
	if _, err := db.Exec(string(content)); err != nil {
		return fmt.Errorf("apply migration: %w", err)
	}
	return nil
}
