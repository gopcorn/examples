package catalog

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gopcorn/kernel/kernel"
	"github.com/gopcorn/kernel/sdk"
)

// start makes a kernel in memory with the catalog. It does the same checks
// as the real server: access levels, flags and timeouts.
func start(t *testing.T) *kernel.Kernel {
	t.Helper()
	k := kernel.New(kernel.WithTimeout(time.Second))
	if err := k.Use(Feature{}); err != nil {
		t.Fatal(err)
	}
	if err := k.Start(); err != nil {
		t.Fatal(err)
	}
	return k
}

func call(k *kernel.Kernel, op, body string, c sdk.Caller) sdk.Response {
	return k.Dispatch(context.Background(), sdk.Request{Feature: "catalog", Op: op, Body: []byte(body), Caller: c})
}

func TestAddThenGet(t *testing.T) {
	k := start(t)
	staff := sdk.Caller{Kind: sdk.Operator, Subject: "staff-1", Scopes: sdk.Scopes("catalog:write")}
	intern := sdk.Caller{Kind: sdk.Operator, Subject: "intern-1"} // no scopes
	anyone := sdk.Caller{}

	if r := call(k, "add", `{"id":"book","name":"A book","price":1200}`, staff); r.Status != 200 {
		t.Fatalf("add: %d %s", r.Status, r.Body)
	}
	if r := call(k, "add", `{"id":"book","name":"A book","price":1200}`, staff); r.Status != 409 {
		t.Fatalf("add twice: %d, want 409", r.Status)
	}
	if r := call(k, "get", `{"id":"book"}`, anyone); r.Status != 200 || !strings.Contains(string(r.Body), `"price":1200`) {
		t.Fatalf("get: %d %s", r.Status, r.Body)
	}
	if r := call(k, "add", `{"id":"pen","name":"A pen","price":150}`, anyone); r.Status != 401 {
		t.Fatalf("anonymous add: %d, want 401", r.Status)
	}

	if r := call(k, "add", `{"id":"pen","name":"A pen","price":150}`, intern); r.Status != 403 {
		t.Fatalf("add without the scope: %d, want 403", r.Status)
	}
}
