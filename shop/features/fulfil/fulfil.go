// features/fulfil/fulfil.go

// Package fulfil takes an order from "reserved" to "shipped", or releases it when
// nobody pays. The steps are operations; the waiting is a workflow.
package fulfil

import (
	"context"
	"errors"

	"github.com/gopcorn/kernel/sdk"
)

// Config is the section features.fulfil of the config file.
type Config struct {
	PayWithin string `yaml:"pay_within"` // how long an order waits for its payment, for example 30m; default 1h
}

// Feature is what the kernel loads.
type Feature struct{}

func (Feature) Name() string { return "fulfil" }

type orderRef struct {
	OrderID string `json:"order_id"`
}

func (r *orderRef) Validate() error {
	if r.OrderID == "" {
		return errors.New("order_id is required")
	}
	return nil
}

type statusResponse struct {
	Status string `json:"status"`
}

type startResponse struct {
	Started bool `json:"started"` // false when a workflow for this order already exists
}

func (Feature) Init(h sdk.Host) error {
	cfg := Config{PayWithin: "1h"}
	if err := h.Config(&cfg); err != nil {
		return err
	}
	wait, err := parseWait(cfg.PayWithin)
	if err != nil {
		return err
	}
	declareOrder(h, wait)

	// set returns the Internal operation that moves an order to a status.
	set := func(name, status string) {
		h.Handle(sdk.Op{
			Name: name, Access: sdk.Internal, Request: orderRef{}, Response: statusResponse{},
			Handle: sdk.JSON(func(ctx context.Context, _ sdk.Request, in orderRef) (statusResponse, error) {
				// A step can run twice: writing the same status again is harmless.
				return statusResponse{Status: status}, h.Store().Put(ctx, "order:"+in.OrderID, []byte(status))
			}),
		})
	}
	set("reserve", "reserved")
	set("ship", "shipped")
	set("release", "released")

	h.Handle(sdk.Op{
		Name: "start", Access: sdk.Public, Request: orderRef{}, Response: startResponse{},
		Handle: sdk.JSON(func(ctx context.Context, r sdk.Request, in orderRef) (startResponse, error) {
			// The id of the workflow is the order id: a second start does nothing.
			started, err := h.Workflows().Start(ctx, "fulfil.order", in.OrderID, r.Body)
			return startResponse{Started: started}, err
		}),
	})
	h.Handle(sdk.Op{
		Name: "paid", Access: sdk.Public, Request: orderRef{}, Response: statusResponse{},
		Handle: sdk.JSON(func(ctx context.Context, _ sdk.Request, in orderRef) (statusResponse, error) {
			err := h.Workflows().Signal(ctx, in.OrderID, "order.paid", nil)
			if errors.Is(err, sdk.ErrWorkflowNotFound) {
				return statusResponse{}, sdk.Err(404, "no_order", "no order with this id is waiting for payment")
			}
			return statusResponse{Status: "paid"}, err
		}),
	})
	h.Handle(sdk.Op{
		Name: "status", Access: sdk.Public, Request: orderRef{}, Response: statusResponse{},
		Handle: sdk.JSON(func(ctx context.Context, _ sdk.Request, in orderRef) (statusResponse, error) {
			v, err := h.Store().Get(ctx, "order:"+in.OrderID)
			if errors.Is(err, sdk.ErrNotFound) {
				return statusResponse{}, sdk.Err(404, "no_order", "unknown order")
			}
			return statusResponse{Status: string(v)}, err
		}),
	})
	return nil
}
