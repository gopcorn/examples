// wallet feature.
// has 3 ops: balance, credit and debit.

package wallet

import "github.com/gopcorn/kernel/sdk"

type Feature struct{}

func (Feature) Name() string    { return "wallet" }
func (Feature) Version() string { return "0.1.0" }

func (Feature) Init(h sdk.Host) error {
	h.Handle(balanceOp(h))
	h.Handle(creditOp(h))
	h.Handle(debitOp(h))

	return nil
}
