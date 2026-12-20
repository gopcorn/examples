// Package orders takes orders. It gets the price from the catalog and
// charges the wallet. It does not import either feature: it sends JSON
// through the kernel.
package orders

import "github.com/gopcorn/kernel/sdk"

// Feature is what the kernel loads.
type Feature struct{}

func (Feature) Name() string    { return "orders" }
func (Feature) Version() string { return "0.1.0" }

func (Feature) Init(h sdk.Host) error {
	h.Handle(placeOp(h))
	h.Handle(mineOp(h))
	return nil
}
