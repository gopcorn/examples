// Package api holds the contracts between features. A feature that needs
// another one imports the contract, never the other feature's code.
package api

import "context"

// Wallet is the service that the wallet feature provides to other features
// that run in the same program (the embedded kernel, or one features process).
type Wallet interface {
	// Debit takes amount from the balance of the user. It fails with
	// 409 insufficient_funds if the balance is too low.
	Debit(ctx context.Context, user string, amount int64) error
	// Credit adds amount to the balance of the user and returns the new balance.
	Credit(ctx context.Context, user string, amount int64) (int64, error)
	// Balance returns the balance of the user.
	Balance(ctx context.Context, user string) (int64, error)
}
