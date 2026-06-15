package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"weather-dashboard/internal/db"
	"github.com/jackc/pgx/v5/pgxpool"
)

// --- Test /health ---

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	healthHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	if rec.Body.String() != "OK" {
		t.Errorf("expected body 'OK', got %q", rec.Body.String())
	}
}

// --- Test /weather: city mancante → 400 ---

func TestWeatherHandler_MissingCity(t *testing.T) {
	pool := connectTestDB(t)

	req := httptest.NewRequest(http.MethodGet, "/weather", nil)
	rec := httptest.NewRecorder()

	weatherHandler(pool).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

// --- Test /weather: city non supportata → 400 ---

func TestWeatherHandler_UnsupportedCity(t *testing.T) {
	pool := connectTestDB(t)

	req := httptest.NewRequest(http.MethodGet, "/weather?city=tokio", nil)
	rec := httptest.NewRecorder()

	weatherHandler(pool).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

// --- Test /weather: città valida → 200 con temperature e wind_speed ---

func TestWeatherHandler_ValidCity(t *testing.T) {
	pool := connectTestDB(t)

	req := httptest.NewRequest(http.MethodGet, "/weather?city=milan", nil)
	rec := httptest.NewRecorder()

	weatherHandler(pool).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var body map[string]any
	json.NewDecoder(rec.Body).Decode(&body)

	if body["temperature"] == nil {
		t.Error("expected temperature in response")
	}
	if body["wind_speed"] == nil {
		t.Error("expected wind_speed in response")
	}
}

// --- Helpers ---

// connectTestDB si connette al PostgreSQL locale e salta il test se non disponibile.
func connectTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := db.Connect("postgres://weather:weather@localhost:5432/weatherdb?sslmode=disable")
	if err != nil {
		t.Skip("PostgreSQL non disponibile, skip test:", err)
	}
	db.Migrate(pool)
	t.Cleanup(func() { pool.Close() })
	return pool
}
