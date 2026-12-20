package orders

import (
	"context"
	"errors"

	"github.com/gopcorn/kernel/sdk"
)

// Order is one order. Its ID is the idempotency key of the request.
type Order struct {
	ID      string `json:"id"`
	User    string `json:"user"`
	Product string `json:"product"`
	Price   int64  `json:"price"`
}

func orderKey(id string) string  { return "order:" + id }
func userKey(user string) string { return "user:" + user }

// userOrderIDs returns the IDs of the orders of a user, oldest first. A user
// without orders gives an empty list. "place" and "mine" both need it.
func userOrderIDs(ctx context.Context, tx sdk.Tx, user string) ([]string, error) {
	ids, err := sdk.GetJSON[[]string](ctx, tx, userKey(user))
	if errors.Is(err, sdk.ErrNotFound) {
		return nil, nil
	}
	return ids, err
}
