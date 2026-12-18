package shop_test

import (
	"context"
	"strings"
	"testing"

	"github.com/gopcorn/examples/shop/catalog"
	"github.com/gopcorn/examples/shop/hello"
	"github.com/gopcorn/kernel/sdk"
	"github.com/gopcorn/kernel/sdk/sdktest"
)

// These tests run one feature on the fake host: no kernel, no database. They
// check the handlers. The kernel checks access levels and scopes, so the tests
// of those are in the embedded example, which runs every feature on a kernel.

func TestHello(t *testing.T) {
	h := sdktest.New(t, hello.Feature{})
	ctx := context.Background()
	if r := h.Do(ctx, "say", sdk.Caller{}, []byte(`{"name":"Sam"}`)); r.Status != 200 || !strings.Contains(string(r.Body), "hello Sam") {
		t.Fatalf("say = %d %s", r.Status, r.Body)
	}
	if r := h.Do(ctx, "say", sdk.Caller{}, []byte(`{}`)); r.Status != 422 {
		t.Fatalf("an empty name must be 422, got %d", r.Status)
	}
	r := h.Do(ctx, "whoami", sdk.Caller{Kind: sdk.EndUser, Subject: "alice"}, nil)
	if r.Status != 200 || !strings.Contains(string(r.Body), `"alice"`) {
		t.Fatalf("whoami = %d %s", r.Status, r.Body)
	}
}

func TestCatalog(t *testing.T) {
	h := sdktest.New(t, catalog.Feature{})
	ctx := context.Background()
	staff := sdk.Caller{Kind: sdk.Operator, Subject: "staff-1", Scopes: sdk.Scopes("catalog:write")}
	if r := h.Do(ctx, "add", staff, []byte(`{"id":"book","name":"A book"}`)); r.Status != 422 {
		t.Fatalf("a product without a price must be 422, got %d", r.Status)
	}
	if r := h.Do(ctx, "add", staff, []byte(`{"id":"book","name":"A book","price":1200}`)); r.Status != 200 {
		t.Fatalf("add = %d %s", r.Status, r.Body)
	}
	if r := h.Do(ctx, "list", sdk.Caller{}, nil); r.Status != 200 || !strings.Contains(string(r.Body), `"book"`) {
		t.Fatalf("list = %d %s", r.Status, r.Body)
	}
	if r := h.Do(ctx, "get", sdk.Caller{}, []byte(`{"id":"nope"}`)); r.Status != 404 {
		t.Fatalf("an unknown product must be 404, got %d", r.Status)
	}
}
