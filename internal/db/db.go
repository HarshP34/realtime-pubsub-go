package db

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

func Connect(dsn string) *sql.DB {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("failed to open db:", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal("failed to connect to db:", err)
	}
	return db
}

func Migrate(db *sql.DB) {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id       TEXT PRIMARY KEY,
			username TEXT NOT NULL,
			email    TEXT NOT NULL
		);

		CREATE TABLE IF NOT EXISTS rooms (
			id   TEXT PRIMARY KEY,
			name TEXT NOT NULL
		);

		CREATE TABLE IF NOT EXISTS room_members (
			room_id TEXT REFERENCES rooms(id) ON DELETE CASCADE,
			user_id TEXT NOT NULL,
			PRIMARY KEY (room_id, user_id)
		);
	`)
	if err != nil {
		log.Fatal("migration failed:", err)
	}
}