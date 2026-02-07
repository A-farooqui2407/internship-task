package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DB wraps the connection pool and provides access to repositories.
type DB struct {
	Pool *pgxpool.Pool
}

// New creates a new DB from a connection string.
func New(ctx context.Context, connString string) (*DB, error) {
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &DB{Pool: pool}, nil
}

// Close closes the connection pool.
func (db *DB) Close() {
	db.Pool.Close()
}
