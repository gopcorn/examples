package reviews

import (
	"context"

	"github.com/gopcorn/examples/shop/features/reviews/reviewsdb"
	"github.com/gopcorn/examples/shop/internal/kdb"
	"github.com/gopcorn/kernel/sdk"
	"github.com/uptrace/bun"
)

// reviewRow is the Bun model of the reviews table.
type reviewRow struct {
	bun.BaseModel `bun:"table:reviews"`
	ProductID     string `bun:",pk"`
	Author        string `bun:",pk"`
	Stars         int
	Comment       string
}

type summaryReq struct {
	Product  string `json:"product"`
	MinStars int    `json:"min_stars"`
	Search   string `json:"search"`
}

type summaryResp struct {
	Total   int64    `json:"total"`
	Average float64  `json:"average"`
	Authors []string `json:"authors"`
	Silent  int      `json:"silent"`
}

func summaryOp(h sdk.Host) sdk.Op {
	return sdk.Op{Name: "summary", Access: sdk.Public, Request: summaryReq{}, Response: summaryResp{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in summaryReq) (summaryResp, error) {
			out := summaryResp{Authors: []string{}}
			err := sdk.InSQL(ctx, h.Store(), func(db sdk.SQL) error {
				// 1. sqlc: a fixed query with typed arguments and results
				stats, err := reviewsdb.New(kdb.PGX{DB: db}).ReviewStats(ctx, in.Product)
				if err != nil {
					return err
				}
				out.Total, out.Average = stats.Total, stats.Average

				// 2. Bun: a query whose filters depend on the request
				var rows []reviewRow
				q := kdb.Bun(db).NewSelect().Model(&rows).Where("product_id = ?", in.Product).Order("author")
				if in.MinStars > 0 {
					q = q.Where("stars >= ?", in.MinStars)
				}
				if in.Search != "" {
					q = q.Where("comment ILIKE ?", "%"+in.Search+"%")
				}
				if err := q.Scan(ctx); err != nil {
					return err
				}
				for _, row := range rows {
					out.Authors = append(out.Authors, row.Author)
				}

				// 3. SQL by hand, exactly as today
				return db.QueryRow(ctx, `SELECT count(*) FROM reviews WHERE product_id = $1 AND comment = ''`,
					in.Product).Scan(&out.Silent)
			})
			return out, err
		}),
	}
}
