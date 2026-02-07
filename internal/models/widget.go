package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Allowed widget types.
const (
	WidgetTypeBanner      = "banner"
	WidgetTypeProductGrid = "product_grid"
	WidgetTypeText        = "text"
	WidgetTypeImage       = "image"
	WidgetTypeSpacer      = "spacer"
)

var ValidWidgetTypes = map[string]bool{
	WidgetTypeBanner:      true,
	WidgetTypeProductGrid: true,
	WidgetTypeText:        true,
	WidgetTypeImage:       true,
	WidgetTypeSpacer:      true,
}

// Widget represents a UI component on a page.
type Widget struct {
	ID        uuid.UUID       `json:"id"`
	PageID    uuid.UUID       `json:"page_id"`
	Type      string          `json:"type"`
	Position  int             `json:"position"`
	Config    json.RawMessage `json:"config,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// CreateWidgetInput is the payload for creating a widget.
type CreateWidgetInput struct {
	Type     string          `json:"type"`
	Position int             `json:"position"`
	Config   json.RawMessage `json:"config,omitempty"`
}

// UpdateWidgetInput is the payload for updating a widget.
type UpdateWidgetInput struct {
	Type     *string         `json:"type,omitempty"`
	Position *int            `json:"position,omitempty"`
	Config   json.RawMessage `json:"config,omitempty"`
}

// ReorderWidgetsInput is the payload for reordering widgets (array of widget IDs in new order).
type ReorderWidgetsInput struct {
	WidgetIDs []uuid.UUID `json:"widget_ids"`
}
