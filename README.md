# Mini App Config API

A simple REST API in Go for managing pages and widgets in a mobile app configuration system (AppDrop backend assignment).

- **Pages** represent screens (e.g. Home, Collection, Product Detail).
- **Widgets** are UI components on a page (e.g. Banner, ProductGrid, Text).

## Tech Stack

- **Go 1.21+**
- **PostgreSQL** (storage, JSONB for widget config)
- **Chi** router, **pgx/v5** driver

## Prerequisites

- Go 1.21 or later
- PostgreSQL (local or remote)

## Database Setup

1. Create a database, e.g.:

   ```bash
   createdb miniapp
   ```

2. Run the schema migration:

   ```bash
   psql -d miniapp -f migrations/001_schema.sql
   ```

   Or from Windows (PowerShell):

   ```powershell
   psql -d miniapp -f migrations/001_schema.sql
   ```

   The script creates `pages` and `widgets` tables with the required columns and constraints.

## How to Run Locally

1. Clone the repo and go to the project directory.

2. Set the database URL (optional if using default). You can copy `.env.example` to `.env` and edit it:

   ```bash
   cp .env.example .env
   # then edit .env (DATABASE_URL, PORT)
   ```

   Or set env vars manually:

   ```bash
   export DATABASE_URL="postgres://user:password@localhost:5432/miniapp?sslmode=disable"
   ```

   Windows (PowerShell):

   ```powershell
   $env:DATABASE_URL = "postgres://user:password@localhost:5432/miniapp?sslmode=disable"
   ```

   Default if unset: `postgres://localhost:5432/miniapp?sslmode=disable`

3. Build and run the API:

   ```bash
   go mod tidy
   go run ./cmd/api
   ```

   Server listens on `:8080` by default. Override with `PORT`, e.g. `PORT=3000 go run ./cmd/api`.

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | /pages | List pages (paginated; see below) |
| GET | /pages/:id | Get single page with its widgets (optional `?widget_type=` filter) |
| POST | /pages | Create a page |
| PUT | /pages/:id | Update a page |
| DELETE | /pages/:id | Delete a page (and its widgets); cannot delete home page |
| POST | /pages/:id/widgets | Add widget to a page |
| POST | /pages/:id/widgets/reorder | Reorder widgets (body: `{"widget_ids": ["uuid", ...]}`) |
| PUT | /widgets/:id | Update a widget |
| DELETE | /widgets/:id | Delete a widget |

### Pagination (GET /pages)

- Query params: `page` (default 1), `limit` (default 20, max 100).
- Response shape: `{ "pages": [...], "meta": { "page": 1, "limit": 20, "total": 42 } }`.

Example: `GET /pages?page=2&limit=10`

### Filter widgets by type (GET /pages/:id)

- Query param: `widget_type` — one of `banner`, `product_grid`, `text`, `image`, `spacer`.
- When set, only widgets of that type are included in the page’s `widgets` array.

Example: `GET /pages/abc-123?widget_type=banner`

### Request logging

- Every request is logged to stdout: `METHOD path status duration size`.

### Validation Rules

- Page `name` and `route` are required; `route` must be unique.
- Only one page can have `is_home: true`.
- Widget `type` must be one of: `banner`, `product_grid`, `text`, `image`, `spacer`.
- Widget `config` is optional; if present it must be valid JSON.

### Error Response Format

All errors use this shape:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Page route already exists"
  }
}
```

Codes used: `VALIDATION_ERROR`, `NOT_FOUND`, `CONFLICT`, `BAD_REQUEST`, `INTERNAL_ERROR`.

## Example API Requests (curl)

Base URL: `http://localhost:8080`. Replace `PAGE_ID` and `WIDGET_ID` with actual UUIDs from responses.

### Pages

**List all pages (paginated)**

```bash
curl -s http://localhost:8080/pages
curl -s "http://localhost:8080/pages?page=2&limit=10"
```

**Create a page (home)**

```bash
curl -s -X POST http://localhost:8080/pages \
  -H "Content-Type: application/json" \
  -d '{"name":"Home","route":"/home","is_home":true}'
```

**Create another page**

```bash
curl -s -X POST http://localhost:8080/pages \
  -H "Content-Type: application/json" \
  -d '{"name":"Collection","route":"/collection","is_home":false}'
```

**Get single page with widgets (optional filter by widget type)**

```bash
curl -s http://localhost:8080/pages/PAGE_ID
curl -s "http://localhost:8080/pages/PAGE_ID?widget_type=banner"
```

**Update a page**

```bash
curl -s -X PUT http://localhost:8080/pages/PAGE_ID \
  -H "Content-Type: application/json" \
  -d '{"name":"Home Screen","route":"/home"}'
```

**Delete a page** (fails if it is the home page)

```bash
curl -s -X DELETE http://localhost:8080/pages/PAGE_ID -w "\n%{http_code}\n"
```

### Widgets

**Add widget to a page**

```bash
curl -s -X POST http://localhost:8080/pages/PAGE_ID/widgets \
  -H "Content-Type: application/json" \
  -d '{"type":"banner","position":0,"config":{"title":"Welcome","image_url":"https://example.com/banner.png"}}'
```

**Add a text widget (no config)**

```bash
curl -s -X POST http://localhost:8080/pages/PAGE_ID/widgets \
  -H "Content-Type: application/json" \
  -d '{"type":"text","position":1}'
```

**Update a widget**

```bash
curl -s -X PUT http://localhost:8080/widgets/WIDGET_ID \
  -H "Content-Type: application/json" \
  -d '{"position":2,"config":{"title":"Updated Banner"}}'
```

**Reorder widgets** (IDs in desired order)

```bash
curl -s -X POST http://localhost:8080/pages/PAGE_ID/widgets/reorder \
  -H "Content-Type: application/json" \
  -d '{"widget_ids":["WIDGET_UUID_2","WIDGET_UUID_1"]}'
```

**Delete a widget**

```bash
curl -s -X DELETE http://localhost:8080/widgets/WIDGET_ID -w "\n%{http_code}\n"
```

## Tests

Run unit tests (validation + handlers with mocks; no DB required):

```bash
go test ./internal/validation/...
go test ./internal/handlers/...
```

Run all tests:

```bash
go test ./...
```

## Project Layout

```
.
├── cmd/api/main.go          # Entry point, router, server
├── internal/
│   ├── db/                  # DB pool, pages and widgets queries
│   ├── handlers/            # HTTP handlers (pages, widgets)
│   ├── middleware/          # Request logging
│   ├── models/              # Request/response and domain structs
│   ├── response/            # Shared error response format
│   └── validation/          # Validation helpers (+ unit tests)
├── migrations/
│   └── 001_schema.sql       # PostgreSQL schema
├── go.mod
└── README.md
```

## SQL Schema

See `migrations/001_schema.sql` for the full schema. Summary:

- **pages**: `id` (UUID), `name`, `route` (unique), `is_home`, `created_at`, `updated_at`
- **widgets**: `id` (UUID), `page_id` (FK to pages, ON DELETE CASCADE), `type`, `position`, `config` (JSONB), `created_at`, `updated_at`

## License

See [LICENSE](LICENSE).
