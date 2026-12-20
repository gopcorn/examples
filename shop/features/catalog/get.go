// Get operation
package catalog

import (
	"context"
	"errors"

	"github.com/gopcorn/kernel/sdk"
)

type getReq struct {
	ID string `json:"id"`
}

func (r *getReq) Validate() error {
	if r.ID == "" {
		return errors.New("id is required")
	}
	return nil
}

func getOp(h sdk.Host) sdk.Op {
	return sdk.Op{
		Name:     "get",
		Access:   sdk.Public,
		Request:  getReq{},
		Response: Product{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in getReq) (Product, error) {
			p, err := loadProduct(ctx, h.Store(), in.ID)
			if errors.Is(err, sdk.ErrNotFound) {
				return Product{}, sdk.Err(404, "not_found", "no product with this id")
			}
			return p, err
		}),
	}
}
