package validation

import (
	"encoding/json"
	"strings"

	"github.com/appdrop/mini-app-config-api/internal/models"
)

// Page validation errors (empty string means valid).
func ValidateCreatePageInput(input *models.CreatePageInput) (code, message string) {
	if input == nil {
		return "VALIDATION_ERROR", "request body is required"
	}
	if strings.TrimSpace(input.Name) == "" {
		return "VALIDATION_ERROR", "page name is required"
	}
	if strings.TrimSpace(input.Route) == "" {
		return "VALIDATION_ERROR", "page route is required"
	}
	return "", ""
}

func ValidateUpdatePageInput(input *models.UpdatePageInput) (code, message string) {
	if input == nil {
		return "", ""
	}
	if input.Name != nil && strings.TrimSpace(*input.Name) == "" {
		return "VALIDATION_ERROR", "page name cannot be empty"
	}
	if input.Route != nil && strings.TrimSpace(*input.Route) == "" {
		return "VALIDATION_ERROR", "page route cannot be empty"
	}
	return "", ""
}

// Widget type must be one of the allowed types.
func ValidateWidgetType(widgetType string) (code, message string) {
	if widgetType == "" {
		return "VALIDATION_ERROR", "widget type is required"
	}
	if !models.ValidWidgetTypes[widgetType] {
		return "VALIDATION_ERROR", "widget type must be one of: banner, product_grid, text, image, spacer"
	}
	return "", ""
}

// Config is optional; if provided it must be valid JSON.
func ValidateWidgetConfig(config json.RawMessage) (code, message string) {
	if len(config) == 0 {
		return "", ""
	}
	if !json.Valid(config) {
		return "VALIDATION_ERROR", "widget config must be valid JSON"
	}
	return "", ""
}
