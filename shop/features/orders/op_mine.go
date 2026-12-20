package orders

import (
	"context"

	"github.com/gopcorn/kernel/sdk"
)

type listResp struct {
	Orders []Order `json:"orders"`
}

func mineOp(h sdk.Host) sdk.Op {
	return sdk.Op{
		Name:     "mine",
		Access:   sdk.User,
		Response: listResp{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, _ struct{}) (listResp, error) {
			out := listResp{Orders: []Order{}}
			ids, err := userOrderIDs(ctx, h.Store(), r.Caller.Subject)
			if err != nil {
				return out, err
			}
			for _, id := range ids {
				o, err := sdk.GetJSON[Order](ctx, h.Store(), orderKey(id))
				if err != nil {
					return out, err
				}
				out.Orders = append(out.Orders, o)
			}
			return out, nil
		}),
	}
}
