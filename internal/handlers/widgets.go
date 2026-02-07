package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/appdrop/mini-app-config-api/internal/db"
	"github.com/appdrop/mini-app-config-api/internal/models"
	"github.com/appdrop/mini-app-config-api/internal/response"
	"github.com/appdrop/mini-app-config-api/internal/validation"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// widgetStore is the minimal interface needed for widget handlers (used by *db.DB and mocks).
type widgetStore interface {
	CreateWidget(ctx context.Context, pageID uuid.UUID, input models.CreateWidgetInput) (*models.Widget, error)
	UpdateWidget(ctx context.Context, id uuid.UUID, input models.UpdateWidgetInput) (*models.Widget, error)
	DeleteWidget(ctx context.Context, id uuid.UUID) error
	ReorderWidgets(ctx context.Context, pageID uuid.UUID, widgetIDs []uuid.UUID) ([]models.Widget, error)
}

type WidgetsHandler struct {
	Store widgetStore
}

// Create adds a widget to a page.
func (h *WidgetsHandler) Create(w http.ResponseWriter, r *http.Request) {
	pageIDStr := chi.URLParam(r, "id")
	pageID, err := uuid.Parse(pageIDStr)
	if err != nil {
		response.WriteError(w, response.CodeBadRequest, "invalid page ID", http.StatusBadRequest)
		return
	}
	var input models.CreateWidgetInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, response.CodeBadRequest, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if code, msg := validation.ValidateWidgetType(input.Type); code != "" {
		response.WriteError(w, code, msg, http.StatusBadRequest)
		return
	}
	if code, msg := validation.ValidateWidgetConfig(input.Config); code != "" {
		response.WriteError(w, code, msg, http.StatusBadRequest)
		return
	}
	widget, err := h.Store.CreateWidget(r.Context(), pageID, input)
	if err != nil {
		if err == db.ErrPageNotFound {
			response.WriteError(w, response.CodeNotFound, "page not found", http.StatusNotFound)
			return
		}
		response.WriteError(w, response.CodeInternal, "failed to create widget", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(widget)
}

// Update updates a widget by ID.
func (h *WidgetsHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.WriteError(w, response.CodeBadRequest, "invalid widget ID", http.StatusBadRequest)
		return
	}
	var input models.UpdateWidgetInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, response.CodeBadRequest, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if input.Type != nil {
		if code, msg := validation.ValidateWidgetType(*input.Type); code != "" {
			response.WriteError(w, code, msg, http.StatusBadRequest)
			return
		}
	}
	if len(input.Config) > 0 {
		if code, msg := validation.ValidateWidgetConfig(input.Config); code != "" {
			response.WriteError(w, code, msg, http.StatusBadRequest)
			return
		}
	}
	widget, err := h.Store.UpdateWidget(r.Context(), id, input)
	if err != nil {
		if err == db.ErrWidgetNotFound {
			response.WriteError(w, response.CodeNotFound, "widget not found", http.StatusNotFound)
			return
		}
		response.WriteError(w, response.CodeInternal, "failed to update widget", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(widget)
}

// Delete deletes a widget by ID.
func (h *WidgetsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.WriteError(w, response.CodeBadRequest, "invalid widget ID", http.StatusBadRequest)
		return
	}
	err = h.Store.DeleteWidget(r.Context(), id)
	if err != nil {
		if err == db.ErrWidgetNotFound {
			response.WriteError(w, response.CodeNotFound, "widget not found", http.StatusNotFound)
			return
		}
		response.WriteError(w, response.CodeInternal, "failed to delete widget", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Reorder reorders widgets on a page (accept array of widget IDs in new order).
func (h *WidgetsHandler) Reorder(w http.ResponseWriter, r *http.Request) {
	pageIDStr := chi.URLParam(r, "id")
	pageID, err := uuid.Parse(pageIDStr)
	if err != nil {
		response.WriteError(w, response.CodeBadRequest, "invalid page ID", http.StatusBadRequest)
		return
	}
	var input models.ReorderWidgetsInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, response.CodeBadRequest, "invalid JSON body", http.StatusBadRequest)
		return
	}
	widgets, err := h.Store.ReorderWidgets(r.Context(), pageID, input.WidgetIDs)
	if err != nil {
		if err == db.ErrPageNotFound {
			response.WriteError(w, response.CodeNotFound, "page not found", http.StatusNotFound)
			return
		}
		response.WriteError(w, response.CodeInternal, "failed to reorder widgets", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(widgets)
}
