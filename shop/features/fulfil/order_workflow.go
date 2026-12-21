// features/fulfil/order_workflow.go

package fulfil

import (
	"time"

	"github.com/gopcorn/kernel/sdk"
)

func parseWait(s string) (time.Duration, error) {
	return time.ParseDuration(s)
}

// declareOrder declares the workflow "fulfil.order". Call it from Init:
//
//	declareOrder(h)
//
// Workflow code is replayed after a restart, so use only w for time, waiting and
// calls: no time.Now, random numbers, goroutines, or direct database and network
// calls. Put such work in an operation of a feature and call it with w.Call; the
// step then runs once and its result is remembered.
func declareOrder(h sdk.Host, payWithin time.Duration) {
	h.Workflow(sdk.Workflow{
		Name: "fulfil.order",
		// Start it from an event: the id of the workflow is the field order_id of the payload.
		// Events arrive at least once; a second start with the same id does nothing.
		// Triggers: []sdk.Trigger{{Topic: "fulfil.requested", IDFrom: "order_id"}},
		//
		// Or start it from an operation: h.Workflows().Start(ctx, "fulfil.order", id, input)
		Run: func(w sdk.WorkflowContext, in []byte) ([]byte, error) {
			if _, err := w.Call("fulfil", "reserve", in); err != nil {
				return nil, err
			}
			if _, paid := w.WaitSignal("order.paid", payWithin); !paid {
				_, err := w.Call("fulfil", "release", in)
				return []byte("released"), err
			}
			if _, err := w.Call("fulfil", "ship", in); err != nil {
				return nil, err
			}
			return []byte("shipped"), nil
		},
	})
}
