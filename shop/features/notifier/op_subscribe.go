package notifier

import (
	"context"
	"encoding/json"

	"github.com/gopcorn/kernel/sdk"
)

// onOrderPlaced handles the event order.placed. The kernel can deliver an
// event more than one time, so the handler remembers each order that it saw.
func onOrderPlaced(h sdk.Host) sdk.EventHandler {
	log := h.Log().With("feature", "notifier")
	return func(ctx context.Context, e sdk.Event) error {
		var o order
		log.InfoContext(ctx, "----Consumed event: ", "data", string(e.Payload))

		if err := json.Unmarshal(e.Payload, &o); err != nil {
			log.WarnContext(ctx, "bad order.placed event", "err", err)
			return nil // a bad event never succeeds, so do not try it again
		}
		return h.Store().InTx(ctx, func(tx sdk.Tx) error {
			if _, err := tx.Get(ctx, "seen:"+o.ID); err == nil {
				return nil // this order was done before
			}
			in, err := loadInbox(ctx, tx, o.User)
			if err != nil {
				return err // an error makes the kernel try the event again
			}
			in.Messages = append(in.Messages, "We got your order "+o.ID+" for "+o.Product+".")
			if err := tx.Put(ctx, "seen:"+o.ID, []byte{1}); err != nil {
				return err
			}
			return sdk.PutJSON(ctx, tx, inboxKey(o.User), in)
		})
	}
}
