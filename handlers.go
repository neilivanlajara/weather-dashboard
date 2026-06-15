package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"weather-dashboard/internal/db"
	"weather-dashboard/internal/weather"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func weatherHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		city := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("city")))
		if city == "" {
			http.Error(w, `{"error":"missing query param: city"}`, http.StatusBadRequest)
			return
		}

		// Check cache first (10 min TTL)
		cached, err := db.GetRecent(pool, city, 10*time.Minute)
		if err == nil {
			log.Printf("cache hit for %s (fetched at %s)", city, cached.FetchedAt.Format(time.RFC3339))
			writeJSON(w, map[string]any{
				"city":        cached.City,
				"temperature": cached.Temperature,
				"wind_speed":  cached.WindSpeed,
				"source":      "cache",
				"fetched_at":  cached.FetchedAt,
			})
			return
		}
		if err != pgx.ErrNoRows {
			log.Printf("DB error for %s: %v", city, err)
		}

		// Call Open-Meteo
		wr, err := weather.Fetch(city)
		if err != nil {
			if strings.Contains(err.Error(), "city not found") {
				http.Error(w, `{"error":"city not supported"}`, http.StatusBadRequest)
				return
			}
			log.Printf("open-meteo error for %s: %v", city, err)
			http.Error(w, `{"error":"upstream weather service unavailable"}`, http.StatusBadGateway)
			return
		}

		// Save to cache
		if err := db.Save(pool, city, wr.CurrentWeather.Temperature, wr.CurrentWeather.WindSpeed); err != nil {
			log.Printf("failed to cache weather for %s: %v", city, err)
		}

		writeJSON(w, map[string]any{
			"city":        city,
			"temperature": wr.CurrentWeather.Temperature,
			"wind_speed":  wr.CurrentWeather.WindSpeed,
			"source":      "api",
		})
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
