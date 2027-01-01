package kdb

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"reflect"

	"github.com/gopcorn/kernel/sdk"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
)

// Bun gives a Bun handle on the transaction of db. Use it only inside the
// InSQL function that gave you db.
func Bun(db sdk.SQL) *bun.DB { return bun.NewDB(Std(db), pgdialect.New()) }

// Std gives a *sql.DB whose every statement runs on the transaction of db.
func Std(db sdk.SQL) *sql.DB { return sql.OpenDB(connector{db}) }

type connector struct{ db sdk.SQL }

func (c connector) Connect(context.Context) (driver.Conn, error) { return conn(c), nil }
func (c connector) Driver() driver.Driver                        { return nil }

type conn struct{ db sdk.SQL }

var errTx = errors.New("kdb: InSQL already holds the transaction; return an error from it to roll back")

func (conn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("kdb: no prepared statements")
}
func (conn) Close() error                             { return nil }
func (conn) Begin() (driver.Tx, error)                { return nil, errTx }
func (conn) CheckNamedValue(*driver.NamedValue) error { return nil } // the kernel converts the values

func (c conn) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	n, err := c.db.Exec(ctx, q, plain(args)...)
	return driver.RowsAffected(n), err
}

// QueryContext reads all rows at once, so that the next statement can run while
// the ORM still walks through them.
func (c conn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.db.Query(ctx, q, plain(args)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	named, ok := rows.(sdk.ColumnRows)
	if !ok {
		return nil, errors.New("kdb: this storage does not name its columns")
	}
	out := &memRows{}
	if out.cols, err = named.Columns(); err != nil {
		return nil, err
	}
	for rows.Next() {
		vals, ptrs := make([]any, len(out.cols)), make([]any, len(out.cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		out.rows = append(out.rows, vals)
	}
	return out, rows.Err()
}

// wide gives the types that database/sql knows. Through the socket a number is
// already an int64 or a float64; inside the kernel an INTEGER is an int32.
func wide(v any) any {
	switch r := reflect.ValueOf(v); r.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32:
		return r.Int()
	case reflect.Uint8, reflect.Uint16, reflect.Uint32:
		return int64(r.Uint())
	case reflect.Float32:
		return r.Float()
	}
	return v
}

func plain(args []driver.NamedValue) []any {
	out := make([]any, len(args))
	for i, a := range args {
		out[i] = a.Value
	}
	return out
}

type memRows struct {
	cols []string
	rows [][]any
}

func (r *memRows) Columns() []string { return r.cols }
func (r *memRows) Close() error      { return nil }
func (r *memRows) Next(dest []driver.Value) error {
	if len(r.rows) == 0 {
		return io.EOF
	}
	for i, v := range r.rows[0] {
		if x, ok := v.(driver.Valuer); ok { // for example a numeric, when the feature runs inside the kernel
			var err error
			if v, err = x.Value(); err != nil {
				return err
			}
		}
		dest[i] = wide(v)
	}
	r.rows = r.rows[1:]
	return nil
}
