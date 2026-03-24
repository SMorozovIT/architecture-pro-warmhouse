package handlers

import (
	"net/http"

	"smarthome/models"
	"smarthome/services"

	"github.com/gin-gonic/gin"
)

type DeviceHandler struct {
	DeviceControlService *services.DeviceControlService
}

func NewDeviceHandler(deviceControlService *services.DeviceControlService) *DeviceHandler {
	return &DeviceHandler{
		DeviceControlService: deviceControlService,
	}
}

func (h *DeviceHandler) RegisterRoutes(router *gin.RouterGroup) {
	devices := router.Group("/devices")
	{
		devices.GET("", h.GetDevices)
		devices.GET("/:id", h.GetDeviceByID)
		devices.POST("", h.CreateDevice)
		devices.POST("/:id/commands", h.ExecuteCommand)
	}
}

func (h *DeviceHandler) GetDevices(c *gin.Context) {
	devices, err := h.DeviceControlService.GetDevices()
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, devices)
}

func (h *DeviceHandler) GetDeviceByID(c *gin.Context) {
	device, err := h.DeviceControlService.GetDevice(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, device)
}

func (h *DeviceHandler) CreateDevice(c *gin.Context) {
	var payload models.DeviceCreate
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	device, err := h.DeviceControlService.CreateDevice(payload)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, device)
}

func (h *DeviceHandler) ExecuteCommand(c *gin.Context) {
	var payload models.DeviceCommand
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	device, err := h.DeviceControlService.ExecuteCommand(c.Param("id"), payload)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, device)
}
