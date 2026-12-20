// Package catalog shows the products of the shop.
package catalog

import (
	"time"

	"github.com/gopcorn/kernel/sdk"
)

// Feature is what the kernel loads.
// an interface with Name and Version methods
// Version is optional
type Feature struct{}

func (Feature) Name() string    { return "catalog" }
func (Feature) Version() string { return "0.1.0" }

// Init only lists the operations.
// each operation is in its own file.
func (Feature) Init(h sdk.Host) error {

	// A cache key space. Each product stays in cache for 5 minutes.
	// keys will have name format = catalog:product:{id}
	// for keys that don't expire, replace TTL with Persistent: true
	h.Keys(sdk.KeySpace{Name: "product", TTL: 5 * time.Minute})
	h.Handle(addOp(h))
	h.Handle(listOp(h))
	h.Handle(getOp(h, h.Key("product")))
	return nil
}
