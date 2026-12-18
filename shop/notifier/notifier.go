// Package notifier reacts to events. No client calls it, except to read the
// inbox. It never calls another feature.
//
// It shows an event handler that is safe to run twice. Events are delivered at
// least once, so sdk.Once keeps a mark with the writes of the handler, in one
// transaction: a repeat of the same event does nothing.
package notifier

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/gopcorn/examples/shop/api"
	"github.com/gopcorn/kernel/sdk"
)

type Feature struct{}

func (Feature) Name() string    { return "notifier" }
func (Feature) Version() string { return "1.0.0" }

type message struct {
	OrderID string `json:"order_id"`
	Text    string `json:"text"`
}

type inboxResp struct {
	Messages []message `json:"messages"`
}

func (Feature) Init(h sdk.Host) error {
	// The key of an event is its order ID: the same order is the same event.
	key := func(e sdk.Event) (string, error) {
		var o api.OrderPlaced
		if err := json.Unmarshal(e.Payload, &o); err != nil || o.ID == "" {
			return "", errors.New("bad order event")
		}
		return o.ID, nil
	}
	// sdk.Once: added with update v1.1.0
	h.Bus().Subscribe(api.OrderPlacedTopic, sdk.Once(h.Store(), key, func(ctx context.Context, tx sdk.Tx, e sdk.Event) error {
		var o api.OrderPlaced
		if err := json.Unmarshal(e.Payload, &o); err != nil {
			return nil
		}
		inbox, err := sdk.GetJSON[[]message](ctx, tx, "inbox:"+o.User)
		if err != nil && !errors.Is(err, sdk.ErrNotFound) {
			return err
		}
		inbox = append(inbox, message{OrderID: o.ID, Text: "Thank you for your order of " + o.Product})
		return sdk.PutJSON(ctx, tx, "inbox:"+o.User, inbox)
	}))

	h.Handle(sdk.Op{
		Name:   "inbox",
		Access: sdk.User,
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, _ struct{}) (inboxResp, error) {
			inbox, err := sdk.GetJSON[[]message](ctx, h.Store(), "inbox:"+r.Caller.Subject)
			if errors.Is(err, sdk.ErrNotFound) {
				return inboxResp{Messages: []message{}}, nil
			}
			return inboxResp{Messages: inbox}, err
		}),
	})
	return nil
}
