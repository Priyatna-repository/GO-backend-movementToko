package repository

import (
	"context"
	"database/sql"
)

// Querier disatukan oleh *sql.DB dan *sql.Tx, supaya method repository yang
// sama bisa dipanggil lepas maupun di dalam transaksi.
type Querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}
