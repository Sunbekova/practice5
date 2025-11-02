package db

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

func InitDB() *sql.DB {
	connStr := "user=postgres password=postgres dbname=bookstore sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed connection to database: %v", err)
	}

	log.Println("Connected to PostgreSQL")
	return db
}
