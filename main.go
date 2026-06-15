package main

import (
	"log"
	"net/http"
	"os"

	"weather-dashboard/internal/db"
)

func connStr() string {
	if v := os.Getenv("DATABASE_URL"); v != "" {
		return v
	}
	return "postgres://weather:weather@localhost:5432/weatherdb?sslmode=disable"
}

func main() {
	pool, err := db.Connect(connStr())
	if err != nil {
		log.Fatalf("DB connection failed: %v", err)
	}
	defer pool.Close()

	if err := db.Migrate(pool); err != nil {
		log.Fatalf("DB migration failed: %v", err)
	}
	log.Println("DB connected and schema ready")

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/weather", weatherHandler(pool))

	log.Println("server listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
