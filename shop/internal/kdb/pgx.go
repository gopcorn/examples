// Package kdb lets sqlc and an ORM run on the transaction that sdk.InSQL gives.
package kdb

import (
	"context"
	"strconv"

	"github.com/gopcorn/kernel/sdk"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// PGX makes an sdk.SQL fit the DBTX interface that sqlc generates for pgx/v5.
type PGX struct{ DB sdk.SQL }

func (p PGX) Exec(ctx context.Context, q string, args ...any) (pgconn.CommandTag, error) {
	n, err := p.DB.Exec(ctx, q, args...)
	return pgconn.NewCommandTag("ROWS " + strconv.FormatInt(n, 10)), err
}

func (p PGX) Query(ctx context.Context, q string, args ...any) (pgx.Rows, error) {
	rows, err := p.DB.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return pgxRows{r: rows}, nil
}

func (p PGX) QueryRow(ctx context.Context, q string, args ...any) pgx.Row {
	return p.DB.QueryRow(ctx, q, args...)
}

// pgxRows passes on the four methods that the generated code calls. The embedded
// interface is nil: it only fills in the rest of pgx.Rows.
type pgxRows struct {
	pgx.Rows
	r sdk.Rows
}

func (p pgxRows) Next() bool             { return p.r.Next() }
func (p pgxRows) Scan(dest ...any) error { return p.r.Scan(dest...) }
func (p pgxRows) Err() error             { return p.r.Err() }
func (p pgxRows) Close()                 { p.r.Close() }
