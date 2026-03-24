package models

type Device struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Location    string         `json:"location"`
	Type        string         `json:"type"`
	State       string         `json:"state"`
	Status      string         `json:"status"`
	LastCommand *DeviceCommand `json:"last_command"`
}

type DeviceCreate struct {
	ID       string `json:"id"`
	Name     string `json:"name" binding:"required"`
	Location string `json:"location" binding:"required"`
}

type DeviceCommand struct {
	Command    string `json:"command" binding:"required"`
	ExecutedAt string `json:"executed_at,omitempty"`
}
