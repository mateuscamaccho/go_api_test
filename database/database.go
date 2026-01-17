package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var DB *sql.DB

func Connect() error {
	dsn := "postgres://postgres:fVuj7cJgzApOAe83@5.161.205.205/evolutionv2_lb?sslmode=disable"

	db, error := sql.Open("pgx", dsn)
	if error != nil {
		return fmt.Errorf("failed to open database: %w", error)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	DB = db
	fmt.Println("✅ Connected to Postgres")
	return nil
}
