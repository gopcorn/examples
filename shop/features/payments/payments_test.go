package payments

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"testing"
	"time"

	"github.com/gopcorn/kernel/sdk"
	"github.com/gopcorn/kernel/sdk/sdktest"
)

const secret = "test-secret-0123456789"

func sign(ts string, body []byte) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(ts + "." + string(body)))
	return "sha256=" + hex.EncodeToString(m.Sum(nil))
}

func TestTopupGuard(t *testing.T) {
	t.Setenv("PAYMENTS_WEBHOOK_SECRET", secret)
	h := sdktest.New(t, Feature{})
	ctx := context.Background()
	body := []byte(`{"ref":"p1","user":"alice","amount":500}`)
	now := strconv.FormatInt(time.Now().Unix(), 10)

	good := sdk.GuardRequest{Body: body, Headers: sdk.Headers{"X-Signature": sign(now, body), "X-Timestamp": now}}
	if err := h.RunGuards(ctx, "topup", good); err != nil {
		t.Fatalf("a good signature was refused: %v", err)
	}
	old := strconv.FormatInt(time.Now().Add(-time.Hour).Unix(), 10)
	replay := sdk.GuardRequest{Body: body, Headers: sdk.Headers{"X-Signature": sign(old, body), "X-Timestamp": old}}
	if err := h.RunGuards(ctx, "topup", replay); err == nil {
		t.Fatal("an old request was accepted")
	}
	forged := sdk.GuardRequest{Body: []byte(`{"ref":"p1","user":"alice","amount":99999}`), Headers: good.Headers}
	if err := h.RunGuards(ctx, "topup", forged); err == nil {
		t.Fatal("a changed body was accepted")
	}
}
