package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/appdrop/mini-app-config-api/internal/db"
	"github.com/appdrop/mini-app-config-api/internal/models"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// mockPageStore is used when only validation is under test (DB never called).
type mockPageStore struct{}

func (mockPageStore) ListPagesPaginated(ctx context.Context, limit, offset int) ([]models.Page, error) {
	return nil, nil
}
func (mockPageStore) CountPages(ctx context.Context) (int, error) { return 0, nil }
func (mockPageStore) GetPageByID(ctx context.Context, id uuid.UUID, withWidgets bool, widgetType string) (*models.Page, error) {
	return nil, nil
}
func (mockPageStore) CreatePage(ctx context.Context, input models.CreatePageInput) (*models.Page, error) {
	return nil, nil
}
func (mockPageStore) UpdatePage(ctx context.Context, id uuid.UUID, input models.UpdatePageInput) (*models.Page, error) {
	return nil, nil
}
func (mockPageStore) DeletePage(ctx context.Context, id uuid.UUID) error { return nil }

// mockWidgetStore is used when only validation is under test.
type mockWidgetStore struct{}

func (mockWidgetStore) CreateWidget(ctx context.Context, pageID uuid.UUID, input models.CreateWidgetInput) (*models.Widget, error) {
	return nil, nil
}
func (mockWidgetStore) UpdateWidget(ctx context.Context, id uuid.UUID, input models.UpdateWidgetInput) (*models.Widget, error) {
	return nil, nil
}
func (mockWidgetStore) DeleteWidget(ctx context.Context, id uuid.UUID) error { return nil }
func (mockWidgetStore) ReorderWidgets(ctx context.Context, pageID uuid.UUID, widgetIDs []uuid.UUID) ([]models.Widget, error) {
	return nil, nil
}

func TestPagesHandler_Create_Validation(t *testing.T) {
	h := &PagesHandler{Store: mockPageStore{}}
	r := chi.NewRouter()
	r.Post("/pages", h.Create)

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
		wantMsg    string
	}{
		{
			name:       "empty name",
			body:       `{"name":"","route":"/home","is_home":false}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
			wantMsg:    "page name is required",
		},
		{
			name:       "whitespace name",
			body:       `{"name":"  \t  ","route":"/home","is_home":false}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
			wantMsg:    "page name is required",
		},
		{
			name:       "empty route",
			body:       `{"name":"Home","route":"","is_home":false}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
			wantMsg:    "page route is required",
		},
		{
			name:       "invalid JSON",
			body:       `{invalid`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "BAD_REQUEST",
			wantMsg:    "invalid JSON body",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/pages", bytes.NewReader([]byte(tt.body)))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			var out struct {
				Error struct {
					Code    string `json:"code"`
					Message string `json:"message"`
				} `json:"error"`
			}
			_ = json.NewDecoder(rec.Body).Decode(&out)
			if out.Error.Code != tt.wantCode {
				t.Errorf("error.code = %q, want %q", out.Error.Code, tt.wantCode)
			}
			if out.Error.Message != tt.wantMsg {
				t.Errorf("error.message = %q, want %q", out.Error.Message, tt.wantMsg)
			}
		})
	}
}

func TestPagesHandler_Update_Validation(t *testing.T) {
	h := &PagesHandler{Store: mockPageStore{}}
	r := chi.NewRouter()
	r.Put("/pages/{id}", h.Update)
	pageID := uuid.New().String()

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
		wantMsg    string
	}{
		{
			name:       "empty name",
			body:       `{"name":""}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
			wantMsg:    "page name cannot be empty",
		},
		{
			name:       "empty route",
			body:       `{"route":""}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
			wantMsg:    "page route cannot be empty",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPut, "/pages/"+pageID, bytes.NewReader([]byte(tt.body)))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			var out struct {
				Error struct {
					Code    string `json:"code"`
					Message string `json:"message"`
				} `json:"error"`
			}
			_ = json.NewDecoder(rec.Body).Decode(&out)
			if out.Error.Code != tt.wantCode {
				t.Errorf("error.code = %q, want %q", out.Error.Code, tt.wantCode)
			}
			if out.Error.Message != tt.wantMsg {
				t.Errorf("error.message = %q, want %q", out.Error.Message, tt.wantMsg)
			}
		})
	}
}

func TestPagesHandler_GetByID_InvalidUUID(t *testing.T) {
	h := &PagesHandler{Store: mockPageStore{}}
	r := chi.NewRouter()
	r.Get("/pages/{id}", h.GetByID)
	req := httptest.NewRequest(http.MethodGet, "/pages/not-a-uuid", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
	var out struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&out)
	if out.Error.Code != "BAD_REQUEST" || out.Error.Message != "invalid page ID" {
		t.Errorf("error = %+v", out.Error)
	}
}

func TestPagesHandler_GetByID_NotFound(t *testing.T) {
	// Store that returns ErrPageNotFound when GetPageByID is called.
	store := &notFoundPageStore{}
	h := &PagesHandler{Store: store}
	r := chi.NewRouter()
	r.Get("/pages/{id}", h.GetByID)
	id := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/pages/"+id.String(), nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
	var out struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&out)
	if out.Error.Code != "NOT_FOUND" || out.Error.Message != "page not found" {
		t.Errorf("error = %+v", out.Error)
	}
}

type notFoundPageStore struct{}

func (notFoundPageStore) ListPagesPaginated(ctx context.Context, limit, offset int) ([]models.Page, error) {
	return nil, nil
}
func (notFoundPageStore) CountPages(ctx context.Context) (int, error) { return 0, nil }
func (notFoundPageStore) GetPageByID(ctx context.Context, id uuid.UUID, withWidgets bool, widgetType string) (*models.Page, error) {
	return nil, db.ErrPageNotFound
}
func (notFoundPageStore) CreatePage(ctx context.Context, input models.CreatePageInput) (*models.Page, error) {
	return nil, nil
}
func (notFoundPageStore) UpdatePage(ctx context.Context, id uuid.UUID, input models.UpdatePageInput) (*models.Page, error) {
	return nil, nil
}
func (notFoundPageStore) DeletePage(ctx context.Context, id uuid.UUID) error { return nil }

func TestWidgetsHandler_Create_Validation(t *testing.T) {
	h := &WidgetsHandler{Store: mockWidgetStore{}}
	r := chi.NewRouter()
	r.Post("/pages/{id}/widgets", h.Create)
	pageID := uuid.New().String()

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
		wantMsg    string
	}{
		{
			name:       "invalid widget type",
			body:       `{"type":"carousel","position":0}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
			wantMsg:    "widget type must be one of: banner, product_grid, text, image, spacer",
		},
		{
			name:       "empty widget type",
			body:       `{"type":"","position":0}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
			wantMsg:    "widget type is required",
		},
		{
			name:       "invalid config JSON",
			body:       `{"type":"banner","position":0,"config":{invalid}}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
			wantMsg:    "widget config must be valid JSON",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/pages/"+pageID+"/widgets", bytes.NewReader([]byte(tt.body)))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			var out struct {
				Error struct {
					Code    string `json:"code"`
					Message string `json:"message"`
				} `json:"error"`
			}
			_ = json.NewDecoder(rec.Body).Decode(&out)
			if out.Error.Code != tt.wantCode {
				t.Errorf("error.code = %q, want %q", out.Error.Code, tt.wantCode)
			}
			if out.Error.Message != tt.wantMsg {
				t.Errorf("error.message = %q, want %q", out.Error.Message, tt.wantMsg)
			}
		})
	}
}
