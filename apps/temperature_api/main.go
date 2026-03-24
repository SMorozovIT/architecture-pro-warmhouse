package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"
)

type temperatureResponse struct {
	Value       float64   `json:"value"`
	Unit        string    `json:"unit"`
	Timestamp   time.Time `json:"timestamp"`
	Location    string    `json:"location"`
	Status      string    `json:"status"`
	SensorID    string    `json:"sensor_id"`
	SensorType  string    `json:"sensor_type"`
	Description string    `json:"description"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/temperature", temperatureByLocationHandler)
	mux.HandleFunc("/temperature/", temperatureBySensorHandler)

	port := getEnv("PORT", "8081")
	addr := ":" + port

	log.Printf("temperature-api listening on %s", addr)
	if err := http.ListenAndServe(addr, withCORS(mux)); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func temperatureByLocationHandler(w http.ResponseWriter, r *http.Request) {
	location := strings.TrimSpace(r.URL.Query().Get("location"))
	sensorID := strings.TrimSpace(r.URL.Query().Get("sensorId"))

	if location == "" {
		location = locationFromSensorID(sensorID)
	}
	if sensorID == "" {
		sensorID = sensorIDFromLocation(location)
	}

	writeJSON(w, http.StatusOK, buildResponse(location, sensorID))
}

func temperatureBySensorHandler(w http.ResponseWriter, r *http.Request) {
	sensorID := strings.TrimPrefix(r.URL.Path, "/temperature/")
	sensorID = strings.TrimSpace(sensorID)

	location := strings.TrimSpace(r.URL.Query().Get("location"))
	if location == "" {
		location = locationFromSensorID(sensorID)
	}
	if sensorID == "" {
		sensorID = sensorIDFromLocation(location)
	}

	writeJSON(w, http.StatusOK, buildResponse(location, sensorID))
}

func buildResponse(location, sensorID string) temperatureResponse {
	return temperatureResponse{
		Value:       randomTemperature(),
		Unit:        "C",
		Timestamp:   time.Now().UTC(),
		Location:    location,
		Status:      "active",
		SensorID:    sensorID,
		SensorType:  "temperature",
		Description: "Randomly generated temperature reading",
	}
}

func randomTemperature() float64 {
	return 18 + rand.Float64()*10
}

func locationFromSensorID(sensorID string) string {
	switch sensorID {
	case "1":
		return "Living Room"
	case "2":
		return "Bedroom"
	case "3":
		return "Kitchen"
	default:
		return "Unknown"
	}
}

func sensorIDFromLocation(location string) string {
	switch location {
	case "Living Room":
		return "1"
	case "Bedroom":
		return "2"
	case "Kitchen":
		return "3"
	default:
		return "0"
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
