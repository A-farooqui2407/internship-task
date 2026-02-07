package db

import (
	"context"
	"errors"

	"github.com/appdrop/mini-app-config-api/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var ErrWidgetNotFound = errors.New("widget not found")

// ListWidgetsByPageID returns widgets for a page ordered by position.
// If widgetType is non-empty, only widgets of that type are returned.
func (db *DB) ListWidgetsByPageID(ctx context.Context, pageID uuid.UUID, widgetType string) ([]models.Widget, error) {
	var rows pgx.Rows
	var err error
	if widgetType != "" && models.ValidWidgetTypes[widgetType] {
		rows, err = db.Pool.Query(ctx, `
			SELECT id, page_id, type, position, config, created_at, updated_at
			FROM widgets WHERE page_id = $1 AND type = $2 ORDER BY position ASC, created_at ASC
		`, pageID, widgetType)
	} else {
		rows, err = db.Pool.Query(ctx, `
			SELECT id, page_id, type, position, config, created_at, updated_at
			FROM widgets WHERE page_id = $1 ORDER BY position ASC, created_at ASC
		`, pageID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanWidgets(rows)
}

// GetWidgetByID returns a single widget by ID.
func (db *DB) GetWidgetByID(ctx context.Context, id uuid.UUID) (*models.Widget, error) {
	row := db.Pool.QueryRow(ctx, `
		SELECT id, page_id, type, position, config, created_at, updated_at
		FROM widgets WHERE id = $1
	`, id)
	var w models.Widget
	err := row.Scan(&w.ID, &w.PageID, &w.Type, &w.Position, &w.Config, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWidgetNotFound
		}
		return nil, err
	}
	return &w, nil
}

// CreateWidget inserts a new widget on the given page.
func (db *DB) CreateWidget(ctx context.Context, pageID uuid.UUID, input models.CreateWidgetInput) (*models.Widget, error) {
	if _, err := db.GetPageByID(ctx, pageID, false, ""); err != nil {
		return nil, err
	}
	row := db.Pool.QueryRow(ctx, `
		INSERT INTO widgets (page_id, type, position, config)
		VALUES ($1, $2, $3, $4)
		RETURNING id, page_id, type, position, config, created_at, updated_at
	`, pageID, input.Type, input.Position, input.Config)
	var w models.Widget
	err := row.Scan(&w.ID, &w.PageID, &w.Type, &w.Position, &w.Config, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &w, nil
}

// UpdateWidget updates a widget by ID.
func (db *DB) UpdateWidget(ctx context.Context, id uuid.UUID, input models.UpdateWidgetInput) (*models.Widget, error) {
	w, err := db.GetWidgetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	typ := w.Type
	position := w.Position
	config := w.Config
	if input.Type != nil {
		typ = *input.Type
	}
	if input.Position != nil {
		position = *input.Position
	}
	if len(input.Config) > 0 {
		config = input.Config
	}
	row := db.Pool.QueryRow(ctx, `
		UPDATE widgets SET type = $1, position = $2, config = $3, updated_at = now()
		WHERE id = $4
		RETURNING id, page_id, type, position, config, created_at, updated_at
	`, typ, position, config, id)
	var out models.Widget
	err = row.Scan(&out.ID, &out.PageID, &out.Type, &out.Position, &out.Config, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteWidget deletes a widget by ID.
func (db *DB) DeleteWidget(ctx context.Context, id uuid.UUID) error {
	cmd, err := db.Pool.Exec(ctx, `DELETE FROM widgets WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrWidgetNotFound
	}
	return nil
}

// ReorderWidgets updates positions of widgets on a page to match the given ID order.
// Widget IDs must belong to the given page.
func (db *DB) ReorderWidgets(ctx context.Context, pageID uuid.UUID, widgetIDs []uuid.UUID) ([]models.Widget, error) {
	if _, err := db.GetPageByID(ctx, pageID, false, ""); err != nil {
		return nil, err
	}
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	for i, wid := range widgetIDs {
		_, err := tx.Exec(ctx, `UPDATE widgets SET position = $1, updated_at = now() WHERE id = $2 AND page_id = $3`, i, wid, pageID)
		if err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return db.ListWidgetsByPageID(ctx, pageID, "")
}

func scanWidgets(rows pgx.Rows) ([]models.Widget, error) {
	var list []models.Widget
	for rows.Next() {
		var w models.Widget
		err := rows.Scan(&w.ID, &w.PageID, &w.Type, &w.Position, &w.Config, &w.CreatedAt, &w.UpdatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, w)
	}
	return list, rows.Err()
}
