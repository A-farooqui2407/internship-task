-- Mini App Config API - Schema
-- Run this against your PostgreSQL database to set up tables.

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE pages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    route VARCHAR(255) NOT NULL UNIQUE,
    is_home BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_pages_route ON pages (route);
CREATE INDEX idx_pages_is_home ON pages (is_home) WHERE is_home = true;

CREATE TABLE widgets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    page_id UUID NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
    type VARCHAR(50) NOT NULL CHECK (type IN ('banner', 'product_grid', 'text', 'image', 'spacer')),
    position INTEGER NOT NULL DEFAULT 0,
    config JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_widgets_page_id ON widgets (page_id);
CREATE INDEX idx_widgets_page_position ON widgets (page_id, position);
