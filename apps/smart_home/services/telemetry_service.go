package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// TelemetryService handles fetching telemetry data from the telemetry microservice.
type TelemetryService struct {
	BaseURL    string
	HTTPClient *http.Client
}

// TelemetryResponse represents the response from the telemetry service.
type TelemetryResponse struct {
	Value       float64   `json:"value"`
	Unit        string    `json:"unit"`
	Timestamp   time.Time `json:"timestamp"`
	Location    string    `json:"location"`
	Status      string    `json:"status"`
	SensorID    string    `json:"sensor_id"`
	SensorType  string    `json:"sensor_type"`
	Description string    `json:"description"`
	HistorySize int       `json:"history_size"`
	Source      string    `json:"source"`
}

func NewTelemetryService(baseURL string) *TelemetryService {
	return &TelemetryService{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *TelemetryService) GetLatestByLocation(location string) (*TelemetryResponse, error) {
	endpoint := fmt.Sprintf("%s/api/v1/telemetry/latest?location=%s", s.BaseURL, url.QueryEscape(location))
	return s.fetch(endpoint)
}

func (s *TelemetryService) GetLatestBySensorID(sensorID string) (*TelemetryResponse, error) {
	endpoint := fmt.Sprintf("%s/api/v1/telemetry/latest?sensorId=%s", s.BaseURL, url.QueryEscape(sensorID))
	return s.fetch(endpoint)
}

func (s *TelemetryService) fetch(endpoint string) (*TelemetryResponse, error) {
	resp, err := s.HTTPClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("error fetching telemetry data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var telemetryResp TelemetryResponse
	if err := json.NewDecoder(resp.Body).Decode(&telemetryResp); err != nil {
		return nil, fmt.Errorf("error decoding telemetry response: %w", err)
	}

	return &telemetryResp, nil
}
