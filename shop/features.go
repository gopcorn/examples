// Package shop is the whole example: seven features that use one kernel.
//
// Both examples run exactly these features. The embedded example builds the
// kernel into its own program; the separate example runs them in a process that
// talks to a kernel that already runs. Only the program around them differs.
//
// From the simplest to the most involved:
//
//	hello     a public operation and a signed-in one             (access, Validate)
//	catalog   the key-value store, scopes, an Internal operation (store, InTx, Requires)
//	wallet    a typed service and operator scopes                 (Provide, Gated)
//	orders    calls, the cache and events                         (Require, CallJSON, Keys, Bus)
//	notifier  an event handler that is safe to repeat             (Subscribe, sdk.Once)
//	reviews   SQL tables and migrations                           (Schema, sdk.SQL)
//	payments  webhooks and callbacks from other systems           (guards, signed URLs)
package shop

import (
	"github.com/gopcorn/examples/shop/catalog"
	"github.com/gopcorn/examples/shop/hello"
	"github.com/gopcorn/examples/shop/notifier"
	"github.com/gopcorn/examples/shop/orders"
	"github.com/gopcorn/examples/shop/payments"
	"github.com/gopcorn/examples/shop/reviews"
	"github.com/gopcorn/examples/shop/wallet"
	"github.com/gopcorn/kernel/sdk"
)

// Features returns every feature of the shop. The order does not matter: the
// kernel calls Provide on all of them before Init.
func Features() []sdk.Feature {
	return []sdk.Feature{
		hello.Feature{},
		catalog.Feature{},
		wallet.Feature{},
		orders.Feature{},
		notifier.Feature{},
		reviews.Feature{},
		payments.Feature{},
	}
}
