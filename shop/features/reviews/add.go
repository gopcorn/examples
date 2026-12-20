package reviews

import (
	"context"
	"errors"

	"github.com/gopcorn/kernel/sdk"
)

type addReq struct {
	Product string `json:"product"`
	Stars   int    `json:"stars"`
	Comment string `json:"comment"`
}

// Validate runs before the handler. The table also refuses bad stars,
// but then the caller gets 500 in place of a clear answer.
func (r *addReq) Validate() error {
	if r.Product == "" || r.Stars < 1 || r.Stars > 5 {
		return errors.New("product and stars from 1 to 5 are required")
	}
	return nil
}

// addOp: a signed-in user writes or changes their review of a product.
func addOp(h sdk.Host) sdk.Op {
	return sdk.Op{
		Name:    "add",
		Access:  sdk.User,
		Request: addReq{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in addReq) (struct{}, error) {
			return struct{}{}, sdk.InSQL(ctx, h.Store(), func(db sdk.SQL) error {
				_, err := db.Exec(ctx, `INSERT INTO reviews (product_id, author, stars, comment) VALUES ($1, $2, $3, $4)
					 ON CONFLICT (product_id, author) DO UPDATE SET stars = EXCLUDED.stars, comment = EXCLUDED.comment`,
					in.Product, r.Caller.Subject, in.Stars, in.Comment)
				return err
			})
		}),
	}
package reviews

import (
	"context"

	"github.com/gopcorn/kernel/sdk"
)

type listResp struct {
	Count   int      `json:"count"`
	Average float64  `json:"average"`
	Reviews []review `json:"reviews"`
}

// listOp: anyone reads the reviews of a product, with the average.
func listOp(h sdk.Host) sdk.Op {
	return sdk.Op{
		Name:     "list",
		Access:   sdk.Public,
		Request:  productReq{},
		Response: listResp{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in productReq) (listResp, error) {
			out := listResp{Reviews: []review{}}
			err := sdk.InSQL(ctx, h.Store(), func(db sdk.SQL) error {
				err := db.QueryRow(ctx,
					`SELECT count(*), coalesce(avg(stars), 0)::float8 FROM reviews WHERE product_id = $1`,
					in.Product).Scan(&out.Count, &out.Average)
				if err != nil {
					return err
				}
				rows, err := db.Query(ctx,
					`SELECT author, stars, comment FROM reviews WHERE product_id = $1 ORDER BY author`,
					in.Product)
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
	}
}}
