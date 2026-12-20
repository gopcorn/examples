package wallet

import (
	"context"
	"errors"

	"github.com/gopcorn/kernel/sdk"
)

type balance struct {
	Amount int64 `json:"amount"`
}

func balanceKey(user string) string {
	return "balance:" + user
}

// loadBalance returns the balance of a user.
// A user without a balance has 0.
// all the 3 ops need this
func loadBalance(ctx context.Context, tx sdk.Tx, user string) (balance, error) {
	b, err := sdk.GetJSON[balance](ctx, tx, balanceKey(user))
	if errors.Is(err, sdk.ErrNotFound) {
		return balance{}, nil
	}
	return b, err
}

// saveBalance writes the balance of a user.
func saveBalance(ctx context.Context, tx sdk.Tx, user string, b balance) error {
	return sdk.PutJSON(ctx, tx, balanceKey(user), b)
}
