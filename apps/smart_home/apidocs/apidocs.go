package apidocs

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed openapi/*.yaml swagger-ui.html
var embeddedFiles embed.FS

var specFiles = map[string]string{
	"app":                    "openapi/app.openapi.yaml",
	"temperature-api":        "openapi/temperature-api.openapi.yaml",
	"telemetry-service":      "openapi/telemetry-service.openapi.yaml",
	"device-control-service": "openapi/device-control-service.openapi.yaml",
}

var swaggerTemplate = template.Must(template.ParseFS(embeddedFiles, "swagger-ui.html"))

type swaggerPageData struct {
	Title   string
	SpecURL string
}

func RegisterRoutes(router *gin.Engine) {
	router.GET("/openapi", openAPIIndex)
	router.GET("/openapi/:name", openAPISpec)
	router.GET("/swagger", swaggerIndex)
	router.GET("/swagger/:name", swaggerPage)
}

func openAPIIndex(c *gin.Context) {
	baseURL := baseURLForRequest(c.Request)
	c.JSON(http.StatusOK, gin.H{
		"swagger_ui": gin.H{
			"app":                    baseURL + "/swagger/app",
			"temperature_api":        baseURL + "/swagger/temperature-api",
			"telemetry_service":      baseURL + "/swagger/telemetry-service",
			"device_control_service": baseURL + "/swagger/device-control-service",
		},
		"openapi": gin.H{
			"app":                    baseURL + "/openapi/app",
			"temperature_api":        baseURL + "/openapi/temperature-api",
			"telemetry_service":      baseURL + "/openapi/telemetry-service",
			"device_control_service": baseURL + "/openapi/device-control-service",
		},
	})
}

func openAPISpec(c *gin.Context) {
	name := c.Param("name")
	specPath, ok := specFiles[name]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "openapi spec not found"})
		return
	}

	content, err := fs.ReadFile(embeddedFiles, specPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read openapi spec"})
		return
	}

	c.Data(http.StatusOK, "application/yaml; charset=utf-8", content)
}

func swaggerIndex(c *gin.Context) {
	baseURL := baseURLForRequest(c.Request)
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, strings.Join([]string{
		"<!DOCTYPE html>",
		"<html lang=\"en\">",
		"<head><meta charset=\"utf-8\"><title>Smart Home Swagger</title></head>",
		"<body style=\"font-family:Arial,sans-serif;margin:40px;line-height:1.6;\">",
		"<h1>Smart Home Swagger</h1>",
		"<p>Available Swagger UI pages:</p>",
		fmt.Sprintf("<ul><li><a href=\"%s/swagger/app\">Main app API</a></li>", baseURL),
		fmt.Sprintf("<li><a href=\"%s/swagger/temperature-api\">Temperature API</a></li>", baseURL),
		fmt.Sprintf("<li><a href=\"%s/swagger/telemetry-service\">Telemetry service</a></li>", baseURL),
		fmt.Sprintf("<li><a href=\"%s/swagger/device-control-service\">Device control service</a></li></ul>", baseURL),
		"<p>Raw OpenAPI specs are available under <code>/openapi/&lt;name&gt;</code>.</p>",
		"</body></html>",
	}, "\n"))
}

func swaggerPage(c *gin.Context) {
	name := c.Param("name")
	if _, ok := specFiles[name]; !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "swagger page not found"})
		return
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	_ = swaggerTemplate.Execute(c.Writer, swaggerPageData{
		Title:   fmt.Sprintf("Swagger UI: %s", name),
		SpecURL: "/openapi/" + name,
	})
}

func baseURLForRequest(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s", scheme, r.Host)
}
