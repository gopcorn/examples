package wallet

import (
	"context"
	"errors"

	"github.com/gopcorn/kernel/sdk"
)

type debitReq struct {
	User   string `json:"user"`
	Amount int64  `json:"amount"`
}

func debitKey(key string) string { return "debit:" + key }

// debitOp: only other features can call it. An outside caller gets 404.
// The idempotency key makes a repeated debit do nothing.
func debitOp(h sdk.Host) sdk.Op {
	return sdk.Op{
		Name:     "debit",
		Access:   sdk.Internal,
		Request:  debitReq{},
		Response: balance{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in debitReq) (balance, error) {
			if r.Key == "" {
				return balance{}, sdk.Err(422, "invalid_request", "a debit needs an idempotency key")
			}
			var out balance
			err := h.Store().InTx(ctx, func(tx sdk.Tx) error {
				// Did a debit with this key happen before? Then return its result.
				done, err := sdk.GetJSON[balance](ctx, tx, debitKey(r.Key))
				if err == nil {
					out = done
					return nil
				}
				if !errors.Is(err, sdk.ErrNotFound) {
					return err
				}
				b, err := loadBalance(ctx, tx, in.User)
				if err != nil {
					return err
				}
				if b.Amount < in.Amount {
					return sdk.Err(409, "insufficient_funds", "the balance is too low")
				}
				b.Amount -= in.Amount
				out = b
				if err := saveBalance(ctx, tx, in.User, b); err != nil {
					return err
				}
				return sdk.PutJSON(ctx, tx, debitKey(r.Key), b)
			})
			return out, err
		}),
	}
}
