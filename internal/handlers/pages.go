package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/appdrop/mini-app-config-api/internal/db"
	"github.com/appdrop/mini-app-config-api/internal/models"
	"github.com/appdrop/mini-app-config-api/internal/response"
	"github.com/appdrop/mini-app-config-api/internal/validation"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const (
	defaultPage  = 1
	defaultLimit = 20
	maxLimit     = 100
)

// pageStore is the minimal interface needed for page handlers (used by *db.DB and mocks).
type pageStore interface {
	ListPagesPaginated(ctx context.Context, limit, offset int) ([]models.Page, error)
	CountPages(ctx context.Context) (int, error)
	GetPageByID(ctx context.Context, id uuid.UUID, withWidgets bool, widgetType string) (*models.Page, error)
	CreatePage(ctx context.Context, input models.CreatePageInput) (*models.Page, error)
	UpdatePage(ctx context.Context, id uuid.UUID, input models.UpdatePageInput) (*models.Page, error)
	DeletePage(ctx context.Context, id uuid.UUID) error
}

type PagesHandler struct {
	Store pageStore
}

// List returns pages (without widgets), with optional pagination via ?page=1&limit=20.
func (h *PagesHandler) List(w http.ResponseWriter, r *http.Request) {
	page := defaultPage
	limit := defaultLimit
	if s := r.URL.Query().Get("page"); s != "" {
		if p, err := strconv.Atoi(s); err == nil && p >= 1 {
			page = p
		}
	}
	if s := r.URL.Query().Get("limit"); s != "" {
		if l, err := strconv.Atoi(s); err == nil && l >= 1 {
			if l > maxLimit {
				l = maxLimit
			}
			limit = l
		}
	}
	offset := (page - 1) * limit
	pages, err := h.Store.ListPagesPaginated(r.Context(), limit, offset)
	if err != nil {
		response.WriteError(w, response.CodeInternal, "failed to list pages", http.StatusInternalServerError)
		return
	}
	total, err := h.Store.CountPages(r.Context())
	if err != nil {
		response.WriteError(w, response.CodeInternal, "failed to count pages", http.StatusInternalServerError)
		return
	}
	if pages == nil {
		pages = []models.Page{}
	}
	result := models.PageListResult{
		Pages: pages,
	}
	result.Meta.Page = page
	result.Meta.Limit = limit
	result.Meta.Total = total
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(result)
}

// GetByID returns a single page with its widgets. Optional query: widget_type to filter widgets (e.g. ?widget_type=banner).
func (h *PagesHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.WriteError(w, response.CodeBadRequest, "invalid page ID", http.StatusBadRequest)
		return
	}
	widgetType := strings.TrimSpace(r.URL.Query().Get("widget_type"))
	page, err := h.Store.GetPageByID(r.Context(), id, true, widgetType)
	if err != nil {
		if err == db.ErrPageNotFound {
			response.WriteError(w, response.CodeNotFound, "page not found", http.StatusNotFound)
			return
		}
		response.WriteError(w, response.CodeInternal, "failed to get page", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(page)
}

// Create creates a new page.
func (h *PagesHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input models.CreatePageInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, response.CodeBadRequest, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if code, msg := validation.ValidateCreatePageInput(&input); code != "" {
		response.WriteError(w, code, msg, http.StatusBadRequest)
		return
	}
	page, err := h.Store.CreatePage(r.Context(), input)
	if err != nil {
		if err == db.ErrRouteExists {
			response.WriteError(w, response.CodeValidationError, "Page route already exists", http.StatusConflict)
			return
		}
		if err == db.ErrHomePageExists {
			response.WriteError(w, response.CodeValidationError, "Another page is already set as home", http.StatusConflict)
			return
		}
		response.WriteError(w, response.CodeInternal, "failed to create page", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(page)
}

// Update updates a page by ID.
func (h *PagesHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.WriteError(w, response.CodeBadRequest, "invalid page ID", http.StatusBadRequest)
		return
	}
	var input models.UpdatePageInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.WriteError(w, response.CodeBadRequest, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if code, msg := validation.ValidateUpdatePageInput(&input); code != "" {
		response.WriteError(w, code, msg, http.StatusBadRequest)
		return
	}
	page, err := h.Store.UpdatePage(r.Context(), id, input)
	if err != nil {
		if err == db.ErrPageNotFound {
			response.WriteError(w, response.CodeNotFound, "page not found", http.StatusNotFound)
			return
		}
		if err == db.ErrRouteExists {
			response.WriteError(w, response.CodeValidationError, "Page route already exists", http.StatusConflict)
			return
		}
		if err == db.ErrHomePageExists {
			response.WriteError(w, response.CodeValidationError, "Another page is already set as home", http.StatusConflict)
			return
		}
		response.WriteError(w, response.CodeInternal, "failed to update page", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(page)
}

// Delete deletes a page (and its widgets). Cannot delete home page.
func (h *PagesHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.WriteError(w, response.CodeBadRequest, "invalid page ID", http.StatusBadRequest)
		return
	}
	err = h.Store.DeletePage(r.Context(), id)
	if err != nil {
		if err == db.ErrPageNotFound {
			response.WriteError(w, response.CodeNotFound, "page not found", http.StatusNotFound)
			return
		}
		if err == db.ErrCannotDeleteHomePage {
			response.WriteError(w, response.CodeValidationError, "Cannot delete the home page", http.StatusConflict)
			return
		}
		response.WriteError(w, response.CodeInternal, "failed to delete page", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
