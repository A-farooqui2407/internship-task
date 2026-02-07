package validation

import (
	"encoding/json"
	"testing"

	"github.com/appdrop/mini-app-config-api/internal/models"
)

func TestValidateCreatePageInput(t *testing.T) {
	tests := []struct {
		name     string
		input    *models.CreatePageInput
		wantCode string
		wantMsg  string
	}{
		{
			name:     "nil input",
			input:    nil,
			wantCode: "VALIDATION_ERROR",
			wantMsg:  "request body is required",
		},
		{
			name:     "empty name",
			input:    &models.CreatePageInput{Name: "", Route: "/home", IsHome: false},
			wantCode: "VALIDATION_ERROR",
			wantMsg:  "page name is required",
		},
		{
			name:     "whitespace name",
			input:    &models.CreatePageInput{Name: "  \t  ", Route: "/home", IsHome: false},
			wantCode: "VALIDATION_ERROR",
			wantMsg:  "page name is required",
		},
		{
			name:     "empty route",
			input:    &models.CreatePageInput{Name: "Home", Route: "", IsHome: false},
			wantCode: "VALIDATION_ERROR",
			wantMsg:  "page route is required",
		},
		{
			name:     "whitespace route",
			input:    &models.CreatePageInput{Name: "Home", Route: "  ", IsHome: false},
			wantCode: "VALIDATION_ERROR",
			wantMsg:  "page route is required",
		},
		{
			name:     "valid",
			input:    &models.CreatePageInput{Name: "Home", Route: "/home", IsHome: true},
			wantCode: "",
			wantMsg:  "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, msg := ValidateCreatePageInput(tt.input)
			if code != tt.wantCode || msg != tt.wantMsg {
				t.Errorf("ValidateCreatePageInput() = (%q, %q), want (%q, %q)", code, msg, tt.wantCode, tt.wantMsg)
			}
		})
	}
}

func TestValidateUpdatePageInput(t *testing.T) {
	empty := ""
	nonEmpty := "Home"
	tests := []struct {
		name     string
		input    *models.UpdatePageInput
		wantCode string
		wantMsg  string
	}{
		{
			name:     "nil input",
			input:    nil,
			wantCode: "",
			wantMsg:  "",
		},
		{
			name:     "empty name",
			input:    &models.UpdatePageInput{Name: &empty},
			wantCode: "VALIDATION_ERROR",
			wantMsg:  "page name cannot be empty",
		},
		{
			name:     "empty route",
			input:    &models.UpdatePageInput{Route: &empty},
			wantCode: "VALIDATION_ERROR",
			wantMsg:  "page route cannot be empty",
		},
		{
			name:     "valid name update",
			input:    &models.UpdatePageInput{Name: &nonEmpty},
			wantCode: "",
			wantMsg:  "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, msg := ValidateUpdatePageInput(tt.input)
			if code != tt.wantCode || msg != tt.wantMsg {
				t.Errorf("ValidateUpdatePageInput() = (%q, %q), want (%q, %q)", code, msg, tt.wantCode, tt.wantMsg)
			}
		})
	}
}

func TestValidateWidgetType(t *testing.T) {
	validTypes := []string{"banner", "product_grid", "text", "image", "spacer"}
	for _, typ := range validTypes {
		code, msg := ValidateWidgetType(typ)
		if code != "" || msg != "" {
			t.Errorf("ValidateWidgetType(%q) = (%q, %q), want (\"\", \"\")", typ, code, msg)
		}
	}
	invalid := []string{"", "Banner", "carousel", "unknown"}
	for _, typ := range invalid {
		code, msg := ValidateWidgetType(typ)
		if code != "VALIDATION_ERROR" {
			t.Errorf("ValidateWidgetType(%q) code = %q, want VALIDATION_ERROR", typ, code)
		}
		if typ == "" && msg != "widget type is required" {
			t.Errorf("ValidateWidgetType(\"\") message = %q", msg)
		}
		if typ != "" && msg != "widget type must be one of: banner, product_grid, text, image, spacer" {
			t.Errorf("ValidateWidgetType(%q) message = %q", typ, msg)
		}
	}
}

func TestValidateWidgetConfig(t *testing.T) {
	tests := []struct {
		name     string
		config   json.RawMessage
		wantCode string
		wantMsg  string
	}{
		{"nil config", nil, "", ""},
		{"empty config", json.RawMessage{}, "", ""},
		{"valid object", json.RawMessage(`{"key":"value"}`), "", ""},
		{"valid array", json.RawMessage(`[1,2]`), "", ""},
		{"invalid JSON", json.RawMessage(`{invalid}`), "VALIDATION_ERROR", "widget config must be valid JSON"},
		{"invalid JSON trailing", json.RawMessage(`{}x`), "VALIDATION_ERROR", "widget config must be valid JSON"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, msg := ValidateWidgetConfig(tt.config)
			if code != tt.wantCode || msg != tt.wantMsg {
				t.Errorf("ValidateWidgetConfig() = (%q, %q), want (%q, %q)", code, msg, tt.wantCode, tt.wantMsg)
			}
		})
	}
}
