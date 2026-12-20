package wallet

import (
	"context"

	"github.com/gopcorn/kernel/sdk"
)

// balanceOp: a signed-in user reads their own balance.
func balanceOp(h sdk.Host) sdk.Op {
	return sdk.Op{
		Name:     "balance",
		Access:   sdk.User, // a signed in user can check their balance.
		Response: balance{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, _ struct{}) (balance, error) {
			return loadBalance(ctx, h.Store(), r.Caller.Subject) // subject is the signed in user
		}),
	}
}
