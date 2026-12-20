// Tests that cover multiple features.
// Package shoptest tests the features of the shop together, in one kernel.
package shoptest

import (
	"context"
	"testing"
	"time"

	"github.com/gopcorn/examples/shop/features/catalog"
	"github.com/gopcorn/examples/shop/features/orders"
	"github.com/gopcorn/examples/shop/features/wallet"
	"github.com/gopcorn/kernel/kernel"
	"github.com/gopcorn/kernel/sdk"
)

var (
	alice = sdk.Caller{Kind: sdk.EndUser, Subject: "alice"}
	staff = sdk.Caller{Kind: sdk.Operator, Subject: "staff-1", Scopes: sdk.Scopes("catalog:write", "wallet:credit")}
)

func TestOrderCharges(t *testing.T) {
	k := kernel.New(kernel.WithTimeout(time.Second))
	for _, f := range []sdk.Feature{catalog.Feature{}, wallet.Feature{}, orders.Feature{}} {
		if err := k.Use(f); err != nil {
			t.Fatal(err)
		}
	}
	if err := k.Start(); err != nil {
		t.Fatal(err)
	}
	call := func(feature, op, key, body string, c sdk.Caller) int {
		r := k.Dispatch(context.Background(), sdk.Request{Feature: feature, Op: op, Key: key, Body: []byte(body), Caller: c})
		return r.Status
	}

	must := func(got, want int, what string) {
		t.Helper()
		if got != want {
			t.Fatalf("%s: got %d, want %d", what, got, want)
		}
	}
	must(call("catalog", "add", "", `{"id":"book","name":"A book","price":1200}`, staff), 200, "add a product")
	must(call("orders", "place", "k1", `{"product":"book"}`, alice), 409, "order with an empty wallet")
	must(call("wallet", "credit", "", `{"user":"alice","amount":2000}`, staff), 200, "credit")
	must(call("orders", "place", "k2", `{"product":"book"}`, alice), 200, "order")
	must(call("orders", "place", "k2", `{"product":"book"}`, alice), 200, "the same order again")
	must(call("wallet", "debit", "x", `{"user":"alice","amount":1}`, alice), 404, "an outside call to an Internal op")

	r := k.Dispatch(context.Background(), sdk.Request{Feature: "wallet", Op: "balance", Caller: alice})
	if string(r.Body) != `{"amount":800}` {
		t.Fatalf("balance: %s, want 800: the repeated order must not charge again", r.Body)
	}
}
