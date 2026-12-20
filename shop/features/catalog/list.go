// List op
package catalog

import (
	"context"

	"github.com/gopcorn/kernel/sdk"
)

type listResp struct {
	Products []Product `json:"products"`
}

func listOp(h sdk.Host) sdk.Op {
	return sdk.Op{
		Name:     "list",
		Access:   sdk.Public,
		Response: listResp{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, _ struct{}) (listResp, error) {
			out := listResp{Products: []Product{}}
			ids, err := loadIndex(ctx, h.Store())
			if err != nil {
				return out, err
			}
			for _, id := range ids {
				p, err := loadProduct(ctx, h.Store(), id)
				if err != nil {
					return out, err
				}
				out.Products = append(out.Products, p)
			}
			return out, nil
		}),
	}
}
