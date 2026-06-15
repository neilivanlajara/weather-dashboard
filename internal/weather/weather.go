package weather

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type CurrentWeather struct {
	Temperature float64 `json:"temperature"`
	WindSpeed   float64 `json:"windspeed"`
	WeatherCode int     `json:"weathercode"`
	Time        string  `json:"time"`
}

type Response struct {
	CurrentWeather CurrentWeather `json:"current_weather"`
}

type geoResult struct {
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Country   string  `json:"country"`
}

type geoResponse struct {
	Results []geoResult `json:"results"`
}

func geocode(city string) (*geoResult, error) {
	u := "https://geocoding-api.open-meteo.com/v1/search?count=1&language=en&format=json&name=" + url.QueryEscape(city)

	resp, err := http.Get(u)
	if err != nil {
		return nil, fmt.Errorf("geocoding unreachable: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading geocoding response: %w", err)
	}

	var gr geoResponse
	if err := json.Unmarshal(body, &gr); err != nil {
		return nil, fmt.Errorf("parsing geocoding JSON: %w", err)
	}

	if len(gr.Results) == 0 {
		return nil, fmt.Errorf("city not found: %s", city)
	}

	return &gr.Results[0], nil
}

func Fetch(city string) (*Response, error) {
	coords, err := geocode(city)
	if err != nil {
		return nil, err
	}

	u := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%v&longitude=%v&current_weather=true",
		coords.Latitude, coords.Longitude,
	)

	resp, err := http.Get(u)
	if err != nil {
		return nil, fmt.Errorf("open-meteo unreachable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("open-meteo returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading weather response: %w", err)
	}

	var wr Response
	if err := json.Unmarshal(body, &wr); err != nil {
		return nil, fmt.Errorf("parsing weather JSON: %w", err)
	}

	return &wr, nil
}
