// Package orders takes an order. It is the busiest feature of the shop:
// it calls the catalog and the wallet, keeps data in the store, keeps the
// latest order in the cache, and tells the others on the bus.
//
// It shows: a typed service (sdk.Require), a call to another feature
// (sdk.CallJSON), the idempotency key, a cache key space, and events.
package orders

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/gopcorn/examples/shop/api"
	"github.com/gopcorn/kernel/sdk"
)

type Feature struct{}

func (Feature) Name() string    { return "orders" }
func (Feature) Version() string { return "1.0.0" }

type placeReq struct {
	Product string `json:"product"`
}

func (r *placeReq) Validate() error {
	if r.Product == "" {
		return sdk.Err(422, "invalid_request", "product is required")
	}
	return nil
}

// Order is what the feature stores and publishes.
type Order = api.OrderPlaced

type product struct {
	ID    string `json:"id"`
	Price int64  `json:"price"`
}

type idReq struct {
	ID string `json:"id"`
}

func (Feature) Init(h sdk.Host) error {
	// Require gets the wallet service. If no feature provides it, the kernel
	// does not start, so the mistake shows at startup and not at the first order.
	wallet := sdk.Require[api.Wallet](h)
	// A key space is declared in Init. With a Redis cache it lives in Redis,
	// under a prefix of this feature; without one, in memory.
	h.Keys(sdk.KeySpace{Name: "recent", TTL: 10 * time.Minute})

	h.Handle(sdk.Op{
		Name:    "place",
		Access:  sdk.User, // the policy file adds the scope orders:place
		Request: placeReq{Product: "book"},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in placeReq) (Order, error) {
			// The Idempotency-Key header is r.Key. A client that repeats a
			// request (a timeout, a retry) sends the same key and gets the same order.
			if r.Key == "" {
				return Order{}, sdk.Err(400, "idempotency_key_required", "send an Idempotency-Key header")
			}
			if old, err := sdk.GetJSON[Order](ctx, h.Store(), "order:"+r.Key); err == nil {
				if old.User == r.Caller.Subject {
					return old, nil
				}
				return Order{}, sdk.Err(409, "key_in_use", "this Idempotency-Key belongs to another user")
			} else if !errors.Is(err, sdk.ErrNotFound) {
				return Order{}, err
			}
			// A call to another feature. It goes back through the kernel, so the
			// feature switch, timeout, rate limit and circuit breaker apply to it.
			p, err := sdk.CallJSON[idReq, product](ctx, h, "catalog", "price", "", idReq{ID: in.Product})
			if err != nil {
				return Order{}, err
			}
			// A typed call to the wallet: a Go interface, checked by the compiler.
			if err := wallet.Debit(ctx, r.Caller.Subject, p.Price); err != nil {
				return Order{}, err
			}
			o := Order{ID: r.Key, User: r.Caller.Subject, Product: p.ID, Price: p.Price}
			body, _ := json.Marshal(o)
			// With Postgres, the order and the event commit in one transaction:
			// the event is never lost, and never sent for an order that was not saved.
			if err := h.Store().InTx(ctx, func(tx sdk.Tx) error {
				return sdk.PutJSON(ctx, tx, "order:"+o.ID, o)
			}); err != nil {
				return Order{}, err
			}
			_ = h.Key("recent").Set(ctx, o.User, body)
			if err := h.Bus().Publish(ctx, sdk.Event{Topic: api.OrderPlacedTopic, Payload: body}); err != nil {
				return Order{}, err
			}
			return o, nil
		}),
	})

	// recent: the latest order of the caller, from the cache.
	h.Handle(sdk.Op{
		Name:   "recent",
		Access: sdk.User,
		Handle: func(ctx context.Context, r sdk.Request) sdk.Response {
			v, ok, err := h.Key("recent").Get(ctx, r.Caller.Subject)
			if err != nil {
				return sdk.Fail(500, "internal", err.Error())
			}
			if !ok {
				return sdk.Fail(404, "not_found", "no recent order")
			}
			return sdk.Response{Status: 200, Body: v}
		},
	})

	// get: an order by ID, only for its owner. A tenant prefix would keep
	// tenants apart in a multi-tenant shop (r.Caller.Tenant).
	h.Handle(sdk.Op{
		Name:   "get",
		Access: sdk.User,
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in idReq) (Order, error) {
			o, err := sdk.GetJSON[Order](ctx, h.Store(), "order:"+in.ID)
			if errors.Is(err, sdk.ErrNotFound) || (err == nil && o.User != r.Caller.Subject) {
				return Order{}, sdk.Err(404, "not_found", "no such order")
			}
			return o, err
		}),
	})
	return nil
}
