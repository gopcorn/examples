package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gopcorn/kernel/kernel"
	"github.com/gopcorn/kernel/kernel/auth"

	"github.com/gopcorn/examples/shop"
)

// The demo keys of shop/config/api-keys.yaml.
const (
	aliceKey = "alice-demo-key-0123456789abcdef"
	bobKey   = "bob-demo-key-0123456789abcdefgh"
	staffKey = "staff-demo-key-0123456789abcdef"

	webhookSecret  = "webhook-secret-0123456789"
	callbackSecret = "callback-secret-0123456789"
)

// newShop runs the whole shop on one kernel with the sign-in config and the
// policy file of the demo, in memory: no Postgres, no Redis. The SQL feature
// (reviews) needs Postgres, so this test leaves it out; the docker-compose
// stacks run it.
func newShop(t *testing.T) *httptest.Server {
	t.Helper()
	t.Setenv("PAYMENTS_WEBHOOK_SECRET", webhookSecret)
	t.Setenv("PAYMENTS_CALLBACK_SECRET", callbackSecret)
	t.Setenv("PUBLIC_URL", "http://shop.test")

	cfgDir, err := filepath.Abs("../shop/config")
	if err != nil {
		t.Fatal(err)
	}
	// auth.yaml names /config/api-keys.yaml, the path inside the container.
	authYAML := "providers:\n  - name: keys\n    api_key:\n      keys_file: " + filepath.Join(cfgDir, "api-keys.yaml") + "\n"
	authFile := filepath.Join(t.TempDir(), "auth.yaml")
	if err := os.WriteFile(authFile, []byte(authYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := auth.LoadFile(authFile)
	if err != nil {
		t.Fatal(err)
	}
	chain, err := auth.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	k := kernel.New(
		kernel.WithTimeout(2*time.Second),
		kernel.WithAuthenticate(chain.Authenticate),
		kernel.WithProtectedHeaders(chain.CredentialHeaders()...),
		kernel.WithPolicyFile(filepath.Join(cfgDir, "policy.yaml")),
		kernel.WithAdminTokens(kernel.AdminToken{Name: "root", Token: "root-demo-token-0123456789", Scopes: []string{"*"}}),
	)
	for _, f := range shop.Features() {
		if f.Name() == "reviews" {
			continue
		}
		if err := k.Use(f); err != nil {
			t.Fatal(err)
		}
	}
	if err := k.Start(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(k.Handler())
	t.Cleanup(srv.Close)
	return srv
}

type reply struct {
	status int
	body   string
}

func call(t *testing.T, srv *httptest.Server, key, path, body string, hdr ...string) reply {
	t.Helper()
	req, _ := http.NewRequest("POST", srv.URL+path, strings.NewReader(body))
	if key != "" {
		req.Header.Set("X-Api-Key", key)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return reply{resp.StatusCode, strings.TrimSpace(string(b))}
}

func want(t *testing.T, what string, got reply, status int, contains string) {
	t.Helper()
	if got.status != status || !strings.Contains(got.body, contains) {
		t.Fatalf("%s: got %d %s, want %d containing %q", what, got.status, got.body, status, contains)
	}
}

func TestAccess(t *testing.T) {
	srv := newShop(t)
	want(t, "public op, anonymous", call(t, srv, "", "/v1/hello/say", `{"name":"Sam"}`), 200, "hello Sam")
	want(t, "validation", call(t, srv, "", "/v1/hello/say", `{}`), 422, "invalid_request")
	want(t, "user op, anonymous", call(t, srv, "", "/v1/hello/whoami", ``), 401, "unauthorized")
	want(t, "user op, signed in", call(t, srv, aliceKey, "/v1/hello/whoami", ``), 200, `"alice"`)
	want(t, "a wrong key is anonymous", call(t, srv, "nope", "/v1/hello/whoami", ``), 401, "unauthorized")

	add := `{"id":"book","name":"A book","price":1200}`
	want(t, "admin op, a user", call(t, srv, aliceKey, "/v1/catalog/add", add), 403, "forbidden")
	want(t, "admin op, an operator with the scope", call(t, srv, staffKey, "/v1/catalog/add", add), 200, `"book"`)
	want(t, "public list", call(t, srv, "", "/v1/catalog/list", ``), 200, `"book"`)
	want(t, "an Internal op is invisible from outside", call(t, srv, staffKey, "/v1/catalog/price", `{"id":"book"}`), 404, "unknown_op")
	want(t, "an unknown feature", call(t, srv, "", "/v1/nothing/here", ``), 404, "unknown_feature")
}

func TestOrder(t *testing.T) {
	srv := newShop(t)
	call(t, srv, staffKey, "/v1/catalog/add", `{"id":"book","name":"A book","price":1200}`)

	want(t, "the policy adds the scope orders:place", call(t, srv, bobKey, "/v1/orders/place", `{"product":"book"}`, "Idempotency-Key", "o0"), 403, "missing_scope")
	want(t, "an idempotency key is required", call(t, srv, aliceKey, "/v1/orders/place", `{"product":"book"}`), 400, "idempotency_key_required")
	want(t, "an empty wallet", call(t, srv, aliceKey, "/v1/orders/place", `{"product":"book"}`, "Idempotency-Key", "o1"), 409, "insufficient_funds")
	want(t, "an unknown product", call(t, srv, aliceKey, "/v1/orders/place", `{"product":"nope"}`, "Idempotency-Key", "o2"), 404, "not_found")
	want(t, "staff credit the wallet", call(t, srv, staffKey, "/v1/wallet/credit", `{"user":"alice","amount":3000}`), 200, `"amount":3000`)
	want(t, "a user cannot credit", call(t, srv, aliceKey, "/v1/wallet/credit", `{"user":"alice","amount":9}`), 403, "forbidden")

	first := call(t, srv, aliceKey, "/v1/orders/place", `{"product":"book"}`, "Idempotency-Key", "o1")
	want(t, "place", first, 200, `"id":"o1"`)
	// The same key again is the same order, and it is charged once.
	want(t, "the same key again", call(t, srv, aliceKey, "/v1/orders/place", `{"product":"book"}`, "Idempotency-Key", "o1"), 200, `"id":"o1"`)
	want(t, "charged once", call(t, srv, aliceKey, "/v1/wallet/balance", ``), 200, `"amount":1800`)
	want(t, "another user cannot take the key", call(t, srv, staffKey, "/v1/orders/place", `{"product":"book"}`, "Idempotency-Key", "o1"), 403, "") // an operator has no orders:place
	want(t, "recent comes from the cache", call(t, srv, aliceKey, "/v1/orders/recent", ``), 200, `"o1"`)
	want(t, "only the owner reads an order", call(t, srv, bobKey, "/v1/orders/get", `{"id":"o1"}`), 404, "not_found")

	// The notifier handles the event, once.
	deadline := time.Now().Add(3 * time.Second)
	for {
		r := call(t, srv, aliceKey, "/v1/notifier/inbox", ``)
		if strings.Count(r.body, `"order_id":"o1"`) == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the inbox never got the message once: %d %s", r.status, r.body)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func sign(secret, ts string, body string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(ts + "." + body))
	return "sha256=" + hex.EncodeToString(m.Sum(nil))
}

func TestPayments(t *testing.T) {
	srv := newShop(t)
	body := `{"ref":"pay-001","user":"alice","amount":2500}`
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	hdr := []string{"X-Timestamp", ts, "X-Signature", sign(webhookSecret, ts, body)}

	want(t, "a signed top-up", call(t, srv, "", "/v1/payments/topup", body, hdr...), 200, "{}")
	want(t, "the provider repeats it", call(t, srv, "", "/v1/payments/topup", body, hdr...), 200, "{}")
	want(t, "credited once", call(t, srv, aliceKey, "/v1/wallet/balance", ``), 200, `"amount":2500`)
	want(t, "a changed amount", call(t, srv, "", "/v1/payments/topup", `{"ref":"pay-001","user":"alice","amount":999999}`, hdr...), 401, "guard_failed")
	want(t, "no signature", call(t, srv, "", "/v1/payments/topup", body), 401, "guard_failed")
	old := strconv.FormatInt(time.Now().Add(-time.Hour).Unix(), 10)
	want(t, "an old request", call(t, srv, "", "/v1/payments/topup", body, "X-Timestamp", old, "X-Signature", sign(webhookSecret, old, body)), 401, "guard_failed")

	// A callback URL for a provider that cannot sign.
	var started struct {
		PaymentID   string `json:"payment_id"`
		CallbackURL string `json:"callback_url"`
	}
	r := call(t, srv, aliceKey, "/v1/payments/start", `{"amount":700}`)
	want(t, "start a payment", r, 200, "callback_url")
	if err := json.Unmarshal([]byte(r.body), &started); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(started.CallbackURL)
	if err != nil {
		t.Fatal(err)
	}
	path := u.RequestURI() // the kernel sees the path and the query
	result := fmt.Sprintf(`{"payment_id":%q,"status":"success"}`, started.PaymentID)

	want(t, "the path alone is not enough", call(t, srv, "", "/v1/payments/result", result), 401, "guard_failed")
	want(t, "the signed URL", call(t, srv, "", path, result), 200, "{}")
	want(t, "the URL works once", call(t, srv, "", path, result), 409, "already_handled")
	want(t, "credited by the callback", call(t, srv, aliceKey, "/v1/wallet/balance", ``), 200, `"amount":3200`)
}
