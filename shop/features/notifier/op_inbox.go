package notifier

import (
	"context"

	"github.com/gopcorn/kernel/sdk"
)

func inboxOp(h sdk.Host) sdk.Op {
	return sdk.Op{
		Name:     "inbox",
		Access:   sdk.User,
		Response: inbox{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, _ struct{}) (inbox, error) {
			return loadInbox(ctx, h.Store(), r.Caller.Subject)
		}),
	}
}
