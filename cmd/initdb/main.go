package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL environment variable not set")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	query := `
		CREATE TABLE IF NOT EXISTS daily_reports (
			id SERIAL PRIMARY KEY,
			report_date DATE NOT NULL,
			fuel_cost NUMERIC(10,2) NOT NULL CHECK (fuel_cost >= 0),
			earnings NUMERIC(10,2) NOT NULL CHECK (earnings >= 0),
			other_expenses NUMERIC(10,2) NOT NULL DEFAULT 0 CHECK (other_expenses >= 0),
			profit NUMERIC(10,2) NOT NULL,
			fuel_percentage INTEGER NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT now()
		);
	`

	_, err = db.Exec(query)
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}

	fmt.Println("Database schema initialized successfully!")
}
