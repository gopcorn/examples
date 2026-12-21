// features/fulfil/fulfil_test.go

package fulfil

import (
	"context"
	"testing"
	"time"

	"github.com/gopcorn/kernel/sdk"
	"github.com/gopcorn/kernel/sdk/sdktest"
)

// newHost runs the feature in a test host. The steps of the workflow call the
// feature's own operations, so the test points each of them at the real handler.
func newHost(t *testing.T, opts ...sdktest.Option) *sdktest.Host {
	h := sdktest.New(t, Feature{}, opts...)
	for _, op := range []string{"reserve", "ship", "release"} {
		h.Stub("fulfil", op, func(ctx context.Context, r sdk.Request) sdk.Response {
			return h.Do(ctx, r.Op, r.Caller, r.Body)
		})
	}
	return h
}

func TestPaidOrderIsShipped(t *testing.T) {
	h := newHost(t)
	start := h.Do(context.Background(), "start", sdk.Caller{}, []byte(`{"order_id":"o1"}`))
	if start.Status != 200 {
		t.Fatalf("%d %s", start.Status, start.Body)
	}
	h.Engine().WaitWaiting(t, "o1", "order.paid")
	h.Do(context.Background(), "paid", sdk.Caller{}, []byte(`{"order_id":"o1"}`))
	if info := h.Engine().Wait(t, "o1"); info.Status != sdk.WorkflowCompleted || string(info.Result) != "shipped" {
		t.Fatalf("%+v", info)
	}
}

func TestUnpaidOrderIsReleased(t *testing.T) {
	h := newHost(t, sdktest.WithConfig(Config{PayWithin: "30m"}))
	if s := h.Do(context.Background(), "start", sdk.Caller{}, []byte(`{"order_id":"o2"}`)); s.Status != 200 {
		t.Fatalf("%d %s", s.Status, s.Body)
	}
	h.Engine().WaitWaiting(t, "o2", "order.paid")
	h.Advance(31 * time.Minute) // the fake clock of the test engine
	if info := h.Engine().Wait(t, "o2"); string(info.Result) != "released" {
		t.Fatalf("%+v", info)
	}
}
