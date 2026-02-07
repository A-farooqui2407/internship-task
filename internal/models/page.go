package models

import (
	"time"

	"github.com/google/uuid"
)

// Page represents a screen in the mobile app.
type Page struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Route     string    `json:"route"`
	IsHome    bool      `json:"is_home"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Widgets   []Widget  `json:"widgets,omitempty"`
}

// CreatePageInput is the payload for creating a page.
type CreatePageInput struct {
	Name   string `json:"name"`
	Route  string `json:"route"`
	IsHome bool   `json:"is_home"`
}

// UpdatePageInput is the payload for updating a page (all fields optional).
type UpdatePageInput struct {
	Name   *string `json:"name,omitempty"`
	Route  *string `json:"route,omitempty"`
	IsHome *bool   `json:"is_home,omitempty"`
}

// PageListResult is the paginated response for GET /pages.
type PageListResult struct {
	Pages []Page `json:"pages"`
	Meta  struct {
		Page  int `json:"page"`
		Limit int `json:"limit"`
		Total int `json:"total"`
	} `json:"meta"`
}
