// Add operation

package catalog

import (
	"context"

	"github.com/gopcorn/kernel/sdk"
)

func addOp(h sdk.Host) sdk.Op {
	return sdk.Op{
		Name:     "add",
		Access:   sdk.Admin,                 // only an operator can add products
		Requires: []string{"catalog:write"}, // any user with this permission can add
		Request:  Product{},
		Response: Product{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in Product) (Product, error) {
			// InTx writes all changes or no changes.
			err := h.Store().InTx(ctx, func(tx sdk.Tx) error {
				ids, err := loadIndex(ctx, tx)
				if err != nil {
					return err
				}
				if _, err := tx.Get(ctx, productKey(in.ID)); err == nil {
					return sdk.Err(409, "exists", "a product with this id exists")
				}
				if err := sdk.PutJSON(ctx, tx, productKey(in.ID), in); err != nil {
					return err
				}
				return sdk.PutJSON(ctx, tx, indexKey, append(ids, in.ID))
			})
			return in, err
		}),
	}
}
