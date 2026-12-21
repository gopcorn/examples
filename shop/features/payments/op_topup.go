package payments

import (
	"context"

	"github.com/gopcorn/kernel/sdk"
)

// topupOp handles topup requests from a provider.
// the provider does not sign in but signs each request.
func topupOp(h sdk.Host) sdk.Op {
	return sdk.Op{
		Name:   "topup",
		Access: sdk.Public,
		Guards: []sdk.Guard{
			sdk.HMACSHA256(
				"X-Signature",
				"PAYMENTS_WEBHOOK_SECRET",
				sdk.HMACOptions{
					Prefix:          "sha256=",
					TimestampHeader: "X-Timestamp",
				},
			),
		},
		Request: topup{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in topup) (struct{}, error) {
			// a provider can send the same payment twice, handle it once.
			if _, err := h.Store().Get(ctx, "ref:"+in.Ref); err == nil {
				return struct{}{}, err
			}

			// a call from another feature skips the access check of wallet.credit.
			// the guard already checked the request.
			if _, err := sdk.CallJSON[creditReq, struct{}](ctx, h, "wallet", "credit", "topup:"+in.Ref, creditReq{
				User:   in.User,
				Amount: in.Amount,
			}); err != nil {
				return struct{}{}, err
			}
			return struct{}{}, h.Store().Put(ctx, "ref:"+in.Ref, []byte(in.User))
		}),
	}
}
