package db

import (
	"context"
	"errors"

	"github.com/appdrop/mini-app-config-api/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrPageNotFound = errors.New("page not found")
var ErrRouteExists = errors.New("page route already exists")
var ErrHomePageExists = errors.New("another page is already set as home")
var ErrCannotDeleteHomePage = errors.New("cannot delete the home page")

// ListPages returns all pages (without widgets). Kept for backward compatibility.
func (db *DB) ListPages(ctx context.Context) ([]models.Page, error) {
	return db.ListPagesPaginated(ctx, 0, 0)
}

// ListPagesPaginated returns pages with limit/offset and total count. Limit 0 means no limit.
func (db *DB) ListPagesPaginated(ctx context.Context, limit, offset int) ([]models.Page, error) {
	var rows pgx.Rows
	var err error
	if limit <= 0 {
		rows, err = db.Pool.Query(ctx, `
			SELECT id, name, route, is_home, created_at, updated_at
			FROM pages ORDER BY created_at ASC
		`)
	} else {
		rows, err = db.Pool.Query(ctx, `
			SELECT id, name, route, is_home, created_at, updated_at
			FROM pages ORDER BY created_at ASC
			LIMIT $1 OFFSET $2
		`, limit, offset)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pages []models.Page
	for rows.Next() {
		var p models.Page
		err := rows.Scan(&p.ID, &p.Name, &p.Route, &p.IsHome, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, err
		}
		pages = append(pages, p)
	}
	return pages, rows.Err()
}

// CountPages returns the total number of pages.
func (db *DB) CountPages(ctx context.Context) (int, error) {
	var n int
	err := db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM pages`).Scan(&n)
	return n, err
}

// GetPageByID returns a single page by ID, optionally with widgets.
// If withWidgets is true and widgetType is non-empty, only widgets of that type are included.
func (db *DB) GetPageByID(ctx context.Context, id uuid.UUID, withWidgets bool, widgetType string) (*models.Page, error) {
	row := db.Pool.QueryRow(ctx, `
		SELECT id, name, route, is_home, created_at, updated_at
		FROM pages WHERE id = $1
	`, id)
	var p models.Page
	err := row.Scan(&p.ID, &p.Name, &p.Route, &p.IsHome, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPageNotFound
		}
		return nil, err
	}
	if withWidgets {
		widgets, err := db.ListWidgetsByPageID(ctx, id, widgetType)
		if err != nil {
			return nil, err
		}
		p.Widgets = widgets
	}
	return &p, nil
}

// CreatePage inserts a new page. Returns error if route exists or is_home conflict.
func (db *DB) CreatePage(ctx context.Context, input models.CreatePageInput) (*models.Page, error) {
	if input.IsHome {
		exists, err := db.hasHomePage(ctx)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, ErrHomePageExists
		}
	}
	row := db.Pool.QueryRow(ctx, `
		INSERT INTO pages (name, route, is_home)
		VALUES ($1, $2, $3)
		RETURNING id, name, route, is_home, created_at, updated_at
	`, input.Name, input.Route, input.IsHome)
	var p models.Page
	err := row.Scan(&p.ID, &p.Name, &p.Route, &p.IsHome, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrRouteExists
		}
		return nil, err
	}
	return &p, nil
}

// UpdatePage updates a page by ID.
func (db *DB) UpdatePage(ctx context.Context, id uuid.UUID, input models.UpdatePageInput) (*models.Page, error) {
	page, err := db.GetPageByID(ctx, id, false, "")
	if err != nil {
		return nil, err
	}
	name := page.Name
	route := page.Route
	isHome := page.IsHome
	if input.Name != nil {
		name = *input.Name
	}
	if input.Route != nil {
		route = *input.Route
	}
	if input.IsHome != nil {
		isHome = *input.IsHome
	}
	if isHome {
		exists, err := db.hasHomePageOtherThan(ctx, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, ErrHomePageExists
		}
	}
	row := db.Pool.QueryRow(ctx, `
		UPDATE pages SET name = $1, route = $2, is_home = $3, updated_at = now()
		WHERE id = $4
		RETURNING id, name, route, is_home, created_at, updated_at
	`, name, route, isHome, id)
	var p models.Page
	err = row.Scan(&p.ID, &p.Name, &p.Route, &p.IsHome, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrRouteExists
		}
		return nil, err
	}
	return &p, nil
}

// DeletePage deletes a page (widgets are deleted by CASCADE).
func (db *DB) DeletePage(ctx context.Context, id uuid.UUID) error {
	page, err := db.GetPageByID(ctx, id, false, "")
	if err != nil {
		return err
	}
	if page.IsHome {
		return ErrCannotDeleteHomePage
	}
	cmd, err := db.Pool.Exec(ctx, `DELETE FROM pages WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrPageNotFound
	}
	return nil
}

// IsHomePage returns true if the given page ID is the home page.
func (db *DB) IsHomePage(ctx context.Context, id uuid.UUID) (bool, error) {
	var isHome bool
	err := db.Pool.QueryRow(ctx, `SELECT is_home FROM pages WHERE id = $1`, id).Scan(&isHome)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, ErrPageNotFound
		}
		return false, err
	}
	return isHome, nil
}

func (db *DB) hasHomePage(ctx context.Context) (bool, error) {
	var n int
	err := db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM pages WHERE is_home = true`).Scan(&n)
	return n > 0, err
}

func (db *DB) hasHomePageOtherThan(ctx context.Context, excludeID uuid.UUID) (bool, error) {
	var n int
	err := db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM pages WHERE is_home = true AND id != $1`, excludeID).Scan(&n)
	return n > 0, err
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if err != nil && errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23505"
	}
	return false
}
