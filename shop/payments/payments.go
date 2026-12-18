// Package payments receives money from a payment provider, in two ways.
//
//   - topup: the provider signs each request (HMAC-SHA256 with a timestamp).
//     A guard in the kernel checks the signature before the handler runs.
//   - start and result: a provider that cannot sign calls back to a URL that
//     this feature made for the payment (a signed callback URL). The URL works
//     once, and only for the operation it was made for.
//
// Both credit the wallet. A guard never signs a caller in: the operations are
// Public, and the handler trusts nothing in the body beyond what it checks.
package payments

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/gopcorn/examples/shop/api"
	"github.com/gopcorn/kernel/sdk"
)

// The names of the environment variables that hold the secrets. The kernel
// reads them for the guards (the stock kernel, or the embedded one). The
// process that makes callback URLs reads PAYMENTS_CALLBACK_SECRET too.
const (
	WebhookSecret  sdk.Secret = "PAYMENTS_WEBHOOK_SECRET"
	CallbackSecret sdk.Secret = "PAYMENTS_CALLBACK_SECRET"
)

type Feature struct{}

func (Feature) Name() string    { return "payments" }
func (Feature) Version() string { return "1.0.0" }

type topup struct {
	Ref    string `json:"ref"` // the ID of the payment at the provider
	User   string `json:"user"`
	Amount int64  `json:"amount"`
}

func (t *topup) Validate() error {
	if t.Ref == "" || t.User == "" || t.Amount <= 0 {
		return sdk.Err(422, "invalid_request", "ref, user and a positive amount are required")
	}
	return nil
}

type startReq struct {
	Amount int64 `json:"amount"`
}

func (r *startReq) Validate() error {
	if r.Amount <= 0 {
		return sdk.Err(422, "invalid_request", "a positive amount is required")
	}
	return nil
}

type startResp struct {
	PaymentID   string `json:"payment_id"`
	CallbackURL string `json:"callback_url"` // give this URL to the provider
}

type payment struct {
	ID     string `json:"id"`
	User   string `json:"user"`
	Amount int64  `json:"amount"`
	Status string `json:"status"` // pending, paid
}

type resultReq struct {
	PaymentID string `json:"payment_id"` // the provider sends back the reference it was given
	Status    string `json:"status"`     // "success" or anything else
}

func (r *resultReq) Validate() error {
	if r.PaymentID == "" {
		return sdk.Err(422, "invalid_request", "payment_id is required")
	}
	return nil
}

func (Feature) Init(h sdk.Host) error {
	wallet := sdk.Require[api.Wallet](h)

	// topup: the provider signs "<timestamp>.<body>" with the shared secret.
	h.Handle(sdk.Op{
		Name:   "topup",
		Access: sdk.Public, // the provider does not sign in...
		Guards: []sdk.Guard{ // ...but it signs each request
			sdk.HMACSHA256("X-Signature", WebhookSecret, sdk.HMACOptions{
				Prefix:          "sha256=",
				TimestampHeader: "X-Timestamp", // a copied request is refused after 5 minutes
			}),
		},
		Callback: true, // startup stops unless a guard authenticates the sender // added with update v1.1.0
		Request:  topup{Ref: "pay-001", User: "alice", Amount: 2500},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in topup) (struct{}, error) {
			// A provider repeats a callback until it gets a 2xx. Credit once.
			return struct{}{}, creditOnce(ctx, h, wallet, "topup:"+in.Ref, in.User, in.Amount)
		}),
	})

	// start: a signed-in user starts a payment. The answer has the callback URL
	// for the provider. The URL is valid for 30 minutes and works once.
	h.Handle(sdk.Op{
		Name:   "start",
		Access: sdk.User,
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in startReq) (startResp, error) {
			key, err := CallbackSecret.Key(os.LookupEnv) // this process needs the secret too
			if err != nil {
				return startResp{}, fmt.Errorf("callback secret: %w", err)
			}
			// The ID of the URL is the ID of the payment. Keep it short and safe.
			id := fmt.Sprintf("pay-%d", time.Now().UnixNano())
			p := payment{ID: id, User: r.Caller.Subject, Amount: in.Amount, Status: "pending"}
			if err := sdk.PutJSON(ctx, h.Store(), "payment:"+id, p); err != nil {
				return startResp{}, err
			}
			base := os.Getenv("PUBLIC_URL")
			if base == "" {
				base = "http://localhost:8080"
			}
			u, err := sdk.SignCallbackURL(key, base, "/v1/payments/result", id, time.Now().Add(30*time.Minute))
			return startResp{PaymentID: id, CallbackURL: u}, err
		}),
	})

	// result: the provider calls back to the URL that start made. The guard
	// checked the signature, the expiry and the path, and the kernel makes the URL
	// work once: a repeat gets 409 already_handled before this handler runs.
	// A failed call (400 or more) leaves the URL free, so the provider's retry works.
	h.Handle(sdk.Op{
		Name:     "result",
		Access:   sdk.Public,
		Callback: true,                                       // added with update v1.1.0
		Guards:   []sdk.Guard{sdk.SignedURL(CallbackSecret)}, // added with update v1.1.0 (sdk.SignedURL, sdk.SignCallbackURL)
		Request:  resultReq{PaymentID: "pay-1", Status: "success"},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in resultReq) (struct{}, error) {
			p, err := sdk.GetJSON[payment](ctx, h.Store(), "payment:"+in.PaymentID)
			if errors.Is(err, sdk.ErrNotFound) {
				return struct{}{}, sdk.Err(404, "not_found", "no such payment")
			}
			if err != nil {
				return struct{}{}, err
			}
			// A signed URL proves that the call used a URL that we made. It does not
			// prove the payment. A real shop asks the provider here (its query API)
			// before it gives value. This example trusts the status in the body.
			if in.Status != "success" {
				p.Status = "failed"
				return struct{}{}, sdk.PutJSON(ctx, h.Store(), "payment:"+p.ID, p)
			}
			if err := creditOnce(ctx, h, wallet, "result:"+p.ID, p.User, p.Amount); err != nil {
				return struct{}{}, err
			}
			p.Status = "paid"
			return struct{}{}, sdk.PutJSON(ctx, h.Store(), "payment:"+p.ID, p)
		}),
	})
	return nil
}

// creditOnce credits the wallet one time for each ref, even when the provider
// repeats the call, or two copies arrive together. The first caller claims the
// ref in one transaction of this feature's store; the second sees the claim and
// does nothing. If the credit fails, the claim is removed and the error goes to
// the provider, which retries.
func creditOnce(ctx context.Context, h sdk.Host, wallet api.Wallet, ref, user string, amount int64) error {
	claimed := false
	err := h.Store().InTx(ctx, func(tx sdk.Tx) error {
		if _, err := tx.Get(ctx, "claim:"+ref); err == nil {
			return nil
		} else if !errors.Is(err, sdk.ErrNotFound) {
			return err
		}
		claimed = true
		return tx.Put(ctx, "claim:"+ref, []byte(user))
	})
	if err != nil || !claimed {
		return err
	}
	if _, err := wallet.Credit(ctx, user, amount); err != nil {
		_ = h.Store().Delete(context.WithoutCancel(ctx), "claim:"+ref)
		return err
	}
	return nil
}
