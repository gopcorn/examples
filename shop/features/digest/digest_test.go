// features/digest/digest_test.go

package digest

import (
	"context"
	"testing"
	"time"

	"github.com/gopcorn/kernel/sdk"
	"github.com/gopcorn/kernel/sdk/sdktest"
)

func TestDigestCountsRuns(t *testing.T) {
	f := &Feature{}
	h := sdktest.New(t, f, sdktest.WithConfig(Config{Interval: 20 * time.Millisecond}))
	run := sdktest.StartRunner(t, f)
	run.WaitReady(time.Second)

	deadline := time.Now().Add(2 * time.Second)
	for f.runs(context.Background()) < 3 {
		if time.Now().After(deadline) {
			t.Fatal("the digest did not run three times")
		}
		time.Sleep(10 * time.Millisecond)
	}
	res := h.Do(context.Background(), "runs", sdk.Caller{}, []byte("{}"))
	if res.Status != 200 {
		t.Fatalf("%d %s", res.Status, res.Body)
	}
	if err := run.Stop(time.Second); err != nil {
		t.Fatal(err)
	}
}
