// Package catalog keeps products in the store of the feature.
//
// It shows the key-value store with a transaction, three access levels, a
// scope that an operator needs to write, and an Internal operation that only
// other features can call.
package catalog

import (
	"context"
	"errors"
	"sort"

	"github.com/gopcorn/kernel/sdk"
)

type Feature struct{}

func (Feature) Name() string    { return "catalog" }
func (Feature) Version() string { return "1.0.0" }

// Product is what the catalog keeps.
type Product struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price int64  `json:"price"` // in the smallest unit, for example cents
}

func (p *Product) Validate() error {
	if p.ID == "" || p.Name == "" || p.Price <= 0 {
		return sdk.Err(422, "invalid_request", "id, name and a positive price are required")
	}
	return nil
}

type idReq struct {
	ID string `json:"id"`
}

type listResp struct {
	Products []Product `json:"products"`
}

func (Feature) Init(h sdk.Host) error {
	// add: only an operator that holds the scope catalog:write.
	h.Handle(sdk.Op{
		Name:     "add",
		Access:   sdk.Admin,
		Requires: []string{"catalog:write"},
		Request:  Product{ID: "book", Name: "A book", Price: 1200},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in Product) (Product, error) {
			// InTx: the product and the index change together, or not at all.
			err := h.Store().InTx(ctx, func(tx sdk.Tx) error {
				ids, err := sdk.GetJSON[[]string](ctx, tx, "index")
				if err != nil && !errors.Is(err, sdk.ErrNotFound) {
					return err
				}
				if !contains(ids, in.ID) {
					ids = append(ids, in.ID)
					sort.Strings(ids)
				}
				if err := sdk.PutJSON(ctx, tx, "product:"+in.ID, in); err != nil {
					return err
				}
				return sdk.PutJSON(ctx, tx, "index", ids)
			})
			return in, err
		}),
	})
	// list: public, so a shop window needs no sign-in.
	h.Handle(sdk.Op{
		Name:   "list",
		Access: sdk.Public,
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, _ struct{}) (listResp, error) {
			out := listResp{Products: []Product{}}
			ids, err := sdk.GetJSON[[]string](ctx, h.Store(), "index")
			if errors.Is(err, sdk.ErrNotFound) {
				return out, nil
			}
			if err != nil {
				return out, err
			}
			for _, id := range ids {
				p, err := sdk.GetJSON[Product](ctx, h.Store(), "product:"+id)
				if err != nil {
					return out, err
				}
				out.Products = append(out.Products, p)
			}
			return out, nil
		}),
	})
	// get: public.
	h.Handle(sdk.Op{
		Name:   "get",
		Access: sdk.Public,
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in idReq) (Product, error) {
			p, err := sdk.GetJSON[Product](ctx, h.Store(), "product:"+in.ID)
			if errors.Is(err, sdk.ErrNotFound) {
				return p, sdk.Err(404, "not_found", "no such product")
			}
			return p, err
		}),
	})
	// price: Internal. A request from outside gets 404 unknown_op. Only another
	// feature can call it, with h.Call or sdk.CallJSON, and the call still goes
	// through the kernel, so the feature switch, the timeout and the circuit
	// breaker apply to it.
	h.Handle(sdk.Op{
		Name:   "price",
		Access: sdk.Internal,
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in idReq) (Product, error) {
			p, err := sdk.GetJSON[Product](ctx, h.Store(), "product:"+in.ID)
			if errors.Is(err, sdk.ErrNotFound) {
				return p, sdk.Err(404, "not_found", "no such product")
			}
			return p, err
		}),
	})
	return nil
}

func contains(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}
