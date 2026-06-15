package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type WeatherRow struct {
	City        string
	Temperature float64
	WindSpeed   float64
	FetchedAt   time.Time
}

func Connect(connStr string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		return nil, fmt.Errorf("creating pool: %w", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("pinging DB: %w", err)
	}
	return pool, nil
}

func Migrate(pool *pgxpool.Pool) error {
	_, err := pool.Exec(context.Background(), `
		CREATE TABLE IF NOT EXISTS weather_cache (
			id          SERIAL PRIMARY KEY,
			city        TEXT NOT NULL,
			temperature REAL NOT NULL,
			wind_speed  REAL NOT NULL,
			fetched_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	return err
}

// GetRecent returns a cached row for city if it's newer than maxAge.
func GetRecent(pool *pgxpool.Pool, city string, maxAge time.Duration) (*WeatherRow, error) {
	row := pool.QueryRow(context.Background(), `
		SELECT city, temperature, wind_speed, fetched_at
		FROM weather_cache
		WHERE city = $1 AND fetched_at > $2
		ORDER BY fetched_at DESC
		LIMIT 1
	`, city, time.Now().Add(-maxAge))

	var r WeatherRow
	if err := row.Scan(&r.City, &r.Temperature, &r.WindSpeed, &r.FetchedAt); err != nil {
		return nil, err
	}
	return &r, nil
}

func Save(pool *pgxpool.Pool, city string, temp, wind float64) error {
	_, err := pool.Exec(context.Background(), `
		INSERT INTO weather_cache (city, temperature, wind_speed)
		VALUES ($1, $2, $3)
	`, city, temp, wind)
	return err
}
