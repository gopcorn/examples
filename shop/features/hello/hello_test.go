// features/hello/hello_test.go

package hello

import (
	"context"
	"strings"
	"testing"

	"github.com/gopcorn/kernel/sdk"
	"github.com/gopcorn/kernel/sdk/sdktest"
)

func TestSay(t *testing.T) {
	h := sdktest.New(t, Feature{})
	res := h.Do(context.Background(), "say", sdk.Caller{}, []byte(`{"name":"Sam"}`))
	if res.Status != 200 || !strings.Contains(string(res.Body), "Sam") {
		t.Fatalf("status %d, body %s", res.Status, res.Body)
	}
}

func TestSayUsesItsConfig(t *testing.T) {
	h := sdktest.New(t, Feature{}, sdktest.WithConfig(Config{Greeting: "Hi"}))
	res := h.Do(context.Background(), "say", sdk.Caller{}, []byte(`{"name":"Sam"}`))
	if !strings.HasPrefix(string(res.Body), `{"message":"Hi, Sam"`) {
		t.Fatalf("body %s", res.Body)
	}
}

func TestSayNeedsAName(t *testing.T) {
	h := sdktest.New(t, Feature{})
	res := h.Do(context.Background(), "say", sdk.Caller{}, []byte(`{}`))
	if res.Status != 422 {
		t.Fatalf("status %d, want 422", res.Status)
	}
}
