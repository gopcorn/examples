package orders

import (
	"context"
	"errors"

	"github.com/gopcorn/kernel/sdk"
)

type placeReq struct {
	Product string `json:"product"`
}

func (r *placeReq) Validate() error {
	if r.Product == "" {
		return errors.New("product is required")
	}
	return nil
}

func placeOp(h sdk.Host) sdk.Op {
	return sdk.Op{
		Name:     "place",
		Access:   sdk.User,
		Request:  placeReq{},
		Response: Order{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in placeReq) (Order, error) {
			if r.Key == "" {
				return Order{}, sdk.Err(422, "invalid_request", "send an Idempotency-Key header")
			}
			user := r.Caller.Subject

			// The same key again? Then return the first order. Do not charge again.
			if o, err := sdk.GetJSON[Order](ctx, h.Store(), orderKey(r.Key)); err == nil {
				if o.User != user {
					return Order{}, sdk.Err(409, "key_in_use", "use a new Idempotency-Key")
				}
				return o, nil
			}

			// 1. Get the price from the catalog.
			p, err := sdk.CallJSON[productReq, product](ctx, h, "catalog", "get", "", productReq{ID: in.Product})
			if err != nil {
				return Order{}, err
			}
			// 2. Charge the wallet. The key makes a repeated debit do nothing.
			if _, err := sdk.CallJSON[debitReq, struct{}](ctx, h, "wallet", "debit", "order:"+r.Key,
				debitReq{User: user, Amount: p.Price}); err != nil {
				return Order{}, err
			}
			// 3. Save the order, and add it to the list of the user.
			o := Order{ID: r.Key, User: user, Product: in.Product, Price: p.Price}
			err = h.Store().InTx(ctx, func(tx sdk.Tx) error {
				ids, err := userOrderIDs(ctx, tx, user)
				if err != nil {
					return err
				}
				if err := sdk.PutJSON(ctx, tx, orderKey(o.ID), o); err != nil {
					return err
				}
				return sdk.PutJSON(ctx, tx, userKey(user), append(ids, o.ID))
			})
			return o, err
		}),
	}
}
