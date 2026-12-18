// Package wallet keeps one balance for each user.
//
// It shows a typed service (api.Wallet) that other features use without
// importing this package, operator scopes, and a debit that is safe to repeat.
package wallet

import (
	"context"
	"errors"

	"github.com/gopcorn/examples/shop/api"
	"github.com/gopcorn/kernel/sdk"
)

type Feature struct{}

func (Feature) Name() string    { return "wallet" }
func (Feature) Version() string { return "1.0.0" }

// Provide publishes the api.Wallet service. The kernel calls Provide on every
// feature before it calls Init, so a feature can Require the service in Init.
func (Feature) Provide(h sdk.Host) error {
	sdk.Provide[api.Wallet](h, store{h}, func(get func() api.Wallet, gate sdk.Gate) api.Wallet {
		return guarded{get: get, gate: gate}
	})
	return nil
}

type creditReq struct {
	User   string `json:"user"`
	Amount int64  `json:"amount"`
}

func (r *creditReq) Validate() error {
	if r.User == "" || r.Amount <= 0 {
		return sdk.Err(422, "invalid_request", "user and a positive amount are required")
	}
	return nil
}

type balanceResp struct {
	Amount int64 `json:"amount"`
}

func (Feature) Init(h sdk.Host) error {
	w := store{h}
	// credit: staff add money. Needs the scope wallet:credit.
	h.Handle(sdk.Op{
		Name:     "credit",
		Access:   sdk.Admin,
		Requires: []string{"wallet:credit"},
		Request:  creditReq{User: "alice", Amount: 1000},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in creditReq) (balanceResp, error) {
			n, err := w.Credit(ctx, in.User, in.Amount)
			return balanceResp{Amount: n}, err
		}),
	})
	// balance: a user reads their own balance. Subject comes from sign-in, so a
	// user cannot read another user's balance.
	h.Handle(sdk.Op{
		Name:   "balance",
		Access: sdk.User,
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, _ struct{}) (balanceResp, error) {
			n, err := w.Balance(ctx, r.Caller.Subject)
			return balanceResp{Amount: n}, err
		}),
	})
	return nil
}

type store struct{ h sdk.Host }

type stored struct {
	Amount int64 `json:"amount"`
}

func (s store) Balance(ctx context.Context, user string) (int64, error) {
	b, err := sdk.GetJSON[stored](ctx, s.h.Store(), "bal:"+user)
	if errors.Is(err, sdk.ErrNotFound) {
		return 0, nil
	}
	return b.Amount, err
}

// Debit reads and writes the balance in one transaction.
func (s store) Debit(ctx context.Context, user string, amount int64) error {
	return s.h.Store().InTx(ctx, func(tx sdk.Tx) error {
		b, err := sdk.GetJSON[stored](ctx, tx, "bal:"+user)
		if err != nil && !errors.Is(err, sdk.ErrNotFound) {
			return err
		}
		if b.Amount < amount {
			return sdk.Err(409, "insufficient_funds", "the balance is too low")
		}
		b.Amount -= amount
		return sdk.PutJSON(ctx, tx, "bal:"+user, b)
	})
}

func (s store) Credit(ctx context.Context, user string, amount int64) (int64, error) {
	var out int64
	err := s.h.Store().InTx(ctx, func(tx sdk.Tx) error {
		b, err := sdk.GetJSON[stored](ctx, tx, "bal:"+user)
		if err != nil && !errors.Is(err, sdk.ErrNotFound) {
			return err
		}
		b.Amount += amount
		out = b.Amount
		return sdk.PutJSON(ctx, tx, "bal:"+user, b)
	})
	return out, err
}

// guarded checks the on/off switch of the wallet before each call. When the
// wallet is switched off, a caller gets 503 feature_disabled. Each method is
// one line with an sdk.Gated function; a method without it is not guarded.
type guarded struct {
	get  func() api.Wallet
	gate sdk.Gate
}

func (g guarded) Balance(ctx context.Context, user string) (int64, error) {
	return sdk.Gated1(g.gate, g.get, api.Wallet.Balance, ctx, user)
}

func (g guarded) Debit(ctx context.Context, user string, amount int64) error {
	return sdk.GatedErr2(g.gate, g.get, api.Wallet.Debit, ctx, user, amount)
}

func (g guarded) Credit(ctx context.Context, user string, amount int64) (int64, error) {
	return sdk.Gated2(g.gate, g.get, api.Wallet.Credit, ctx, user, amount)
}
