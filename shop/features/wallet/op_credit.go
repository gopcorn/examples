package wallet

import (
	"context"
	"errors"

	"github.com/gopcorn/kernel/sdk"
)

type creditReq struct {
	User   string `json:"user"`
	Amount int64  `json:"amount"`
}

func (r *creditReq) Validate() error {
	if r.User == "" || r.Amount <= 0 {
		return errors.New("user and a positive amount are required")
	}
	return nil
}

// creditOp: staff add money to the wallet of a user.
func creditOp(h sdk.Host) sdk.Op {
	return sdk.Op{
		Name:     "credit",
		Access:   sdk.Admin,
		Requires: []string{"wallet:credit"},
		Request:  creditReq{},
		Response: balance{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in creditReq) (balance, error) {
			var out balance
			err := h.Store().InTx(ctx, func(tx sdk.Tx) error {
				b, err := loadBalance(ctx, tx, in.User)
				if err != nil {
					return err
				}
				b.Amount += in.Amount
				out = b
				return saveBalance(ctx, tx, in.User, b)
			})
			return out, err
		}),
	}
}
