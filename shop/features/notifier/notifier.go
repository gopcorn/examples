// features/notifier/notifier.go

// Package notifier is a feature of the kernel. It imports only the sdk.
package notifier

import "github.com/gopcorn/kernel/sdk"

type Feature struct{}

func (Feature) Name() string    { return "notifier" }
func (Feature) Version() string { return "0.1.0" }

func (Feature) Init(h sdk.Host) error {

	// subscribe to the topic (internal bus/ kafka topic)
	h.Bus().Subscribe("order.placed", onOrderPlaced(h))
	h.Handle(inboxOp(h))

	return nil
}
