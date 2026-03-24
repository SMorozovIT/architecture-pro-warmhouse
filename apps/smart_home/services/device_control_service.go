package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"smarthome/models"
)

// DeviceControlService handles communication with the device-control microservice.
type DeviceControlService struct {
	BaseURL    string
	HTTPClient *http.Client
}

func NewDeviceControlService(baseURL string) *DeviceControlService {
	return &DeviceControlService{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *DeviceControlService) GetDevices() ([]models.Device, error) {
	resp, err := s.HTTPClient.Get(fmt.Sprintf("%s/api/v1/devices", s.BaseURL))
	if err != nil {
		return nil, fmt.Errorf("error fetching devices: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var devices []models.Device
	if err := json.NewDecoder(resp.Body).Decode(&devices); err != nil {
		return nil, fmt.Errorf("error decoding device list: %w", err)
	}

	return devices, nil
}

func (s *DeviceControlService) GetDevice(id string) (*models.Device, error) {
	resp, err := s.HTTPClient.Get(fmt.Sprintf("%s/api/v1/devices/%s", s.BaseURL, id))
	if err != nil {
		return nil, fmt.Errorf("error fetching device: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var device models.Device
	if err := json.NewDecoder(resp.Body).Decode(&device); err != nil {
		return nil, fmt.Errorf("error decoding device: %w", err)
	}

	return &device, nil
}

func (s *DeviceControlService) CreateDevice(payload models.DeviceCreate) (*models.Device, error) {
	return s.sendJSON(http.MethodPost, fmt.Sprintf("%s/api/v1/devices", s.BaseURL), payload)
}

func (s *DeviceControlService) ExecuteCommand(id string, payload models.DeviceCommand) (*models.Device, error) {
	return s.sendJSON(http.MethodPost, fmt.Sprintf("%s/api/v1/devices/%s/commands", s.BaseURL, id), payload)
}

func (s *DeviceControlService) sendJSON(method, endpoint string, payload any) (*models.Device, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("error encoding request: %w", err)
	}

	req, err := http.NewRequest(method, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error performing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var device models.Device
	if err := json.NewDecoder(resp.Body).Decode(&device); err != nil {
		return nil, fmt.Errorf("error decoding device response: %w", err)
	}

	return &device, nil
}
