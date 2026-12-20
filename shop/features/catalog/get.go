// Get operation
package catalog

import (
	"context"
	"encoding/json"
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

func getOp(h sdk.Host, cache sdk.KeyHandle) sdk.Op {
	return sdk.Op{
		Name:     "get",
		Access:   sdk.Public,
		Request:  getReq{},
		Response: Product{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in getReq) (Product, error) {
			var p Product
			// 1. Look in cache
			if b, ok, err := cache.Get(ctx, in.ID); err == nil && ok {
				if json.Unmarshal(b, &p) == nil {
					return p, nil
				}
			}
			// 2. if not in redis, read the store.
			p, err := loadProduct(ctx, h.Store(), in.ID)
			if errors.Is(err, sdk.ErrNotFound) {
				return Product{}, sdk.Err(404, "not_found", "no product with this id")
			}
			if err != nil {
				return Product{}, err
			}

			// 3. save in redis
			if b, err := json.Marshal(p); err == nil {
				_ = cache.Set(ctx, in.ID, b)
			}
			return p, err
		}),
	}
}
