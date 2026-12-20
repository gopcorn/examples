/**
* model has the types, keys to the store etc that more than one op uses in this feature
**/
package catalog

import (
	"context"
	"errors"

	"github.com/gopcorn/kernel/sdk"
)

type Product struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price int64  `json:"price"`
}

// Validate runs before the handler of "add". An error becomes the answer.
func (p *Product) Validate() error {
	if p.ID == "" || p.Name == "" || p.Price <= 0 {
		return errors.New("id, name and a positive price are required")
	}
	return nil
}

// The store keeps keys and values. These are the keys of this feature:
//
//	product:<id>  one Product
//	index         the IDs of all products, in the order they were added
const indexKey = "catalog:index"

func productKey(id string) string { return "catalog:product:" + id }

// loadIndex returns the IDs of all products. No products yet is not an error.
// "add" and "list" both need it. tx can be the store or a transaction.
func loadIndex(ctx context.Context, tx sdk.Tx) ([]string, error) {
	ids, err := sdk.GetJSON[[]string](ctx, tx, indexKey)
	if errors.Is(err, sdk.ErrNotFound) {
		return nil, nil
	}
	return ids, err
}

// loadProduct returns one product. A missing product gives sdk.ErrNotFound.
func loadProduct(ctx context.Context, tx sdk.Tx, id string) (Product, error) {
	return sdk.GetJSON[Product](ctx, tx, productKey(id))
}
