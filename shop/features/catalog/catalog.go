// features/catalog/catalog.go

// Package catalog is a feature of the kernel. It imports only the sdk.
// This feature shows the products in the store.

package catalog

import (
	"context"
	"errors"
	"fmt"

	"github.com/gopcorn/kernel/sdk"
)

// Feature is what the kernel loads.
type Feature struct{}

// Name returns the name of the feature.
// must be unique in the project.
func (Feature) Name() string { return "catalog" }

// Version returns the version of the feature.
func (Feature) Version() string { return "0.1.0" }

// Product is one item in the shop.
// Price is in cents.
// also, the format when returning one book.
type Product struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price uint64 `json:"price"`
}

// Validate validates the new product.
func (p *Product) Validate() error {
	if p.ID == "" {
		return errors.New("id is required")
	}
	if p.Name == "" {
		return errors.New("name is required")
	}

	if p.Price <= 0 {
		return fmt.Errorf("price is invalid")
	}
	return nil
}

// listResp : is the response when we list the catalog.
type listResp struct {
	Products []Product `json:"products"`
}

// getReq: request for one book
type getReq struct {
	ID string `json:"id"`
}

// Validate : validates the get request
// if an error is there, it is returned.
func (r *getReq) Validate() error {
	if r.ID == "" {
		return errors.New("id is required")
	}
	return nil
}

// the kernel store stores keys and values.
// keys must be unique.
// catalog:product:{id} : the key to a single product.
// catalog:index : all product ids in order of addition, array.

var indexKey = "catalog:index"

func productKey(id string) string { return fmt.Sprintf("catalog:product:%s", id) }

// Init initiates the feature and defins operations
func (Feature) Init(h sdk.Host) error {
	// ------------
	// op. Add product.
	// only Admin can add a product.
	h.Handle(sdk.Op{
		Name:     "add",
		Access:   sdk.Admin,                 // only the admin can add products.
		Requires: []string{"catalog:write"}, // only an operator with this scope can add products
		Request:  Product{},
		Response: Product{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in Product) (Product, error) {
			// InTx writes all changes/no changes.
			// here we have 4 store operations.
			err := h.Store().InTx(ctx, func(tx sdk.Tx) error {
				pKey := productKey(in.ID)
				h.Log().InfoContext(ctx, "Saving new product", "id", in.ID, "storeKey", pKey)

				// 1. read all data in indexKey.
				// ignore not_found error, just means this is the first product.
				ids, err := sdk.GetJSON[[]string](ctx, tx, indexKey)
				if err != nil && !errors.Is(err, sdk.ErrNotFound) {
					h.Log().WarnContext(ctx, "failed to read index key", "key", indexKey, "err", err)
					return err
				}

				// 2. try to read the specific product from existing memory.
				_, err = sdk.GetJSON[Product](ctx, tx, productKey(in.ID))
				if err == nil {
					h.Log().InfoContext(ctx, "product already exists", "id", in.ID, "storeKey", pKey, "err", err)
					return sdk.Err(409, "exists", "product exists")
				}

				// 3. Save product in its own key.
				h.Log().InfoContext(ctx, "Save new product", "id", in.ID, "storeKey", pKey)
				err = sdk.PutJSON(ctx, tx, pKey, in)
				if err != nil {
					h.Log().WarnContext(ctx, "saved product successfully", "id", in.ID, "storeKey", pKey)
					return err
				}

				// 4. append the product id to the index.
				h.Log().InfoContext(ctx, "appending product id to index key", "id", in.ID, "indexKey", indexKey)
				err = sdk.PutJSON(ctx, tx, indexKey, append(ids, in.ID))
				if err != nil {
					h.Log().WarnContext(ctx, "failed to append id to indexKey", "id", in.ID, "indexKey", indexKey, "err", err)
					return err
				}
				h.Log().InfoContext(ctx, "Done with saving product", "id", in.ID)
				return nil
			})
			return in, err
		}),
	})

	// ------
	// List op lists all products from store.
	h.Handle(sdk.Op{
		Name:     "list",
		Access:   sdk.Public,
		Response: listResp{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, _ struct{}) (listResp, error) {
			h.Log().InfoContext(ctx, "reading all products from the store.")
			out := listResp{Products: []Product{}} // empty list.

			// read index list and then loop through it reading each product.
			ids, err := sdk.GetJSON[[]string](ctx, h.Store(), indexKey)
			// if the key is not found, then there is no catalog.
			if errors.Is(err, sdk.ErrNotFound) {
				h.Log().InfoContext(ctx, "no products found in index.")
				return out, nil
			}

			if err != nil {
				h.Log().WarnContext(ctx, "failed to list index", "err", err)
				return out, err
			}

			// read the products from the index.
			for _, id := range ids {
				p, err := sdk.GetJSON[Product](ctx, h.Store(), productKey(id))
				if err != nil {
					h.Log().WarnContext(ctx, "failed to read product", "id", id, "err", err)
					return out, err
				}

				out.Products = append(out.Products, p)
			}
			h.Log().InfoContext(ctx, "found products", "len", len(out.Products))
			return out, nil

		}),
	})

	// ---------
	// op get: get one product
	h.Handle(sdk.Op{
		Name:     "get",
		Access:   sdk.Public,
		Request:  getReq{},
		Response: Product{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in getReq) (Product, error) {
			pKey := productKey(in.ID)
			h.Log().InfoContext(ctx, "getting product", "id", in.ID, "key", pKey)
			p, err := sdk.GetJSON[Product](ctx, h.Store(), pKey)
			if err != nil {
				h.Log().WarnContext(ctx, "failed to get product", "id", in.ID, "err", err)
				return Product{}, sdk.Err(404, "not_found", "product not found")
			}

			h.Log().InfoContext(ctx, "product found", "id", in.ID)

			return p, nil
		}),
	})

	// ------
	// op dummy. where we don't need sdk.JSON, we don't need store.
	h.Handle(sdk.Op{
		Name:   "dummy",
		Access: sdk.Public,
		Handle: func(ctx context.Context, r sdk.Request) sdk.Response {
			if len(r.Body) == 0 {
				return sdk.Fail(400, "bad_request", "send a body")
			}
			return sdk.Response{Status: 200, Body: r.Body}
		},
	})

	return nil

}
