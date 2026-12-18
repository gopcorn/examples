// Package reviews keeps reviews in its own SQL table.
//
// It shows SQL migrations (applied by the kernel at startup, once, in order),
// and queries inside a transaction. The feature has no database connection and
// no password: the SQL runs on the kernel, as a database user of this feature.
package reviews

import (
	"context"
	"embed"
	"io/fs"

	"github.com/gopcorn/kernel/sdk"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Feature struct{}

func (Feature) Name() string    { return "reviews" }
func (Feature) Version() string { return "1.0.0" }

type addReq struct {
	Product string `json:"product"`
	Stars   int    `json:"stars"`
	Comment string `json:"comment"`
}

func (r *addReq) Validate() error {
	if r.Product == "" || r.Stars < 1 || r.Stars > 5 {
		return sdk.Err(422, "invalid_request", "product and stars from 1 to 5 are required")
	}
	return nil
}

type productReq struct {
	Product string `json:"product"`
}

type review struct {
	Author  string `json:"author"`
	Stars   int    `json:"stars"`
	Comment string `json:"comment"`
}

type listResp struct {
	Count   int      `json:"count"`
	Average float64  `json:"average"`
	Reviews []review `json:"reviews"`
}

// withSQL runs fn in a transaction that can run SQL. A storage without SQL
// gets 501.
func withSQL(ctx context.Context, h sdk.Host, fn func(db sdk.SQL) error) error {
	return h.Store().InTx(ctx, func(tx sdk.Tx) error {
		db, ok := tx.(sdk.SQL)
		if !ok {
			return sdk.Err(501, "no_sql", "this storage has no SQL")
		}
		return fn(db)
	})
}

func (Feature) Init(h sdk.Host) error {
	sub, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return err
	}
	h.Schema(sdk.Schema{Migrations: sub})

	// add: a signed-in user writes or changes their review of a product.
	h.Handle(sdk.Op{
		Name:    "add",
		Access:  sdk.User,
		Request: addReq{Product: "book", Stars: 5, Comment: "Very good"},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in addReq) (struct{}, error) {
			return struct{}{}, withSQL(ctx, h, func(db sdk.SQL) error {
				_, err := db.Exec(ctx, `INSERT INTO reviews (product_id, author, stars, comment) VALUES ($1, $2, $3, $4)
					ON CONFLICT (product_id, author) DO UPDATE SET stars = EXCLUDED.stars, comment = EXCLUDED.comment`,
					in.Product, r.Caller.Subject, in.Stars, in.Comment)
				return err
			})
		}),
	})

	// list: anyone reads the reviews of a product, with the average.
	h.Handle(sdk.Op{
		Name:     "list",
		Access:   sdk.Public,
		Request:  productReq{Product: "book"},
		Response: listResp{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in productReq) (listResp, error) {
			out := listResp{Reviews: []review{}}
			err := withSQL(ctx, h, func(db sdk.SQL) error {
				if err := db.QueryRow(ctx,
					`SELECT count(*), coalesce(avg(stars), 0)::float8 FROM reviews WHERE product_id = $1`,
					in.Product).Scan(&out.Count, &out.Average); err != nil {
					return err
				}
				rows, err := db.Query(ctx,
					`SELECT author, stars, comment FROM reviews WHERE product_id = $1 ORDER BY author`, in.Product)
				if err != nil {
					return err
				}
				defer rows.Close()
				for rows.Next() {
					var rv review
					if err := rows.Scan(&rv.Author, &rv.Stars, &rv.Comment); err != nil {
						return err
					}
					out.Reviews = append(out.Reviews, rv)
				}
				return rows.Err()
			})
			return out, err
		}),
	})
	return nil
}
