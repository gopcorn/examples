// Package catalog shows the products of the shop.
package catalog

import "github.com/gopcorn/kernel/sdk"

// Feature is what the kernel loads.
// an interface with Name and Version methods
// Version is optional
type Feature struct{}

func (Feature) Name() string    { return "catalog" }
func (Feature) Version() string { return "0.1.0" }

// Init only lists the operations.
// each operation is in its own file.
func (Feature) Init(h sdk.Host) error {
	h.Handle(addOp(h))
	h.Handle(listOp(h))
	h.Handle(getOp(h))
	return nil
}
