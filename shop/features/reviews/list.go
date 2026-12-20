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
}
