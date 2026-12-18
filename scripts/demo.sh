#!/usr/bin/env bash
# demo.sh: a guided tour of the shop, from the simplest call to the most involved.
# It works against both examples (embedded and separate), because they run the same
# features. Every step says what it shows and checks the answer; the script exits 1
# if any answer is not the one that is expected.
#
#   scripts/demo.sh                      # the kernel at http://localhost:8080
#   BASE=http://localhost:9090 scripts/demo.sh
#
# The keys and tokens are the demo values of shop/config. They are public: never use
# them anywhere that matters.
set -u
BASE="${BASE:-http://localhost:8081}"
ALICE=alice-demo-key-0123456789abcdef   # a user with the scope orders:place
BOB=bob-demo-key-0123456789abcdefgh     # a user without it
STAFF=staff-demo-key-0123456789abcdef   # an operator: catalog:write, wallet:credit
OPS=ops-demo-token-0123456789           # admin token: read, metrics
FLAGS=flags-demo-token-0123456789       # admin token: read, flags:write
WEBHOOK_SECRET="${PAYMENTS_WEBHOOK_SECRET:-demo-webhook-secret-0123456789}"
RUN="$(date +%s)"                       # makes the keys of this run different from the last run

pass=0; failed=0
if [ -t 1 ]; then G=$'\033[32m'; R=$'\033[31m'; B=$'\033[1m'; D=$'\033[2m'; N=$'\033[0m'; else G=; R=; B=; D=; N=; fi

section() { printf '\n%s== %s%s\n' "$B" "$1" "$N"; }
note()    { printf '   %s%s%s\n' "$D" "$1" "$N"; }

# call LABEL EXPECTED_STATUS EXPECTED_TEXT METHOD PATH [curl args...]  (sets $body and $status)
call() {
  local label="$1" want="$2" text="$3" method="$4" path="$5"; shift 5
  local out
  out="$(curl -s -m 15 -X "$method" -w '\n%{http_code}' "$@" "$BASE$path")"
  status="${out##*$'\n'}"; body="${out%$'\n'*}"
  if [ "$status" = "$want" ] && { [ -z "$text" ] || printf '%s' "$body" | grep -q -- "$text"; }; then
    pass=$((pass+1)); printf '  %sPASS%s  %s %s(%s)%s\n' "$G" "$N" "$label" "$D" "$status" "$N"
  else
    failed=$((failed+1)); printf '  %sFAIL%s  %s: want %s %s, got %s %s\n' "$R" "$N" "$label" "$want" "$text" "$status" "$body"
  fi
}
post() { local l="$1" w="$2" t="$3" p="$4" key="$5" data="$6"; shift 6; call "$l" "$w" "$t" POST "$p" ${key:+-H "X-Api-Key: $key"} -d "$data" "$@"; }
admin() { local l="$1" w="$2" t="$3" m="$4" p="$5" tok="$6"; shift 6; call "$l" "$w" "$t" "$m" "$p" -H "Authorization: Bearer $tok" "$@"; }
field() { printf '%s' "$body" | sed -n "s/.*\"$1\":\([0-9]*\).*/\1/p" | head -1; }
text()  { printf '%s' "$body" | sed -n "s/.*\"$1\":\"\([^\"]*\)\".*/\1/p" | head -1; }

section "0. The kernel is ready"
for i in $(seq 1 60); do curl -sf "$BASE/readyz" >/dev/null && break; sleep 2; done
call "GET /readyz answers 200 once the features are loaded and the storage answers" 200 "" GET /readyz
# A switch that an earlier run left behind (the switches are kept in Postgres) must not spoil this run.
for f in wallet orders; do curl -s -o /dev/null -X PUT -H "Authorization: Bearer $FLAGS" -d '{"enabled":true}' "$BASE/admin/features/$f"; done
curl -s -o /dev/null -X PUT -H "Authorization: Bearer $FLAGS" -d '{"enabled":null}' "$BASE/admin/features/orders/tenants/acme"

section "1. hello: access levels and validation"
note "Public needs no sign-in. User needs a key. The kernel answers before the feature runs."
post "a public operation, anonymous"        200 "hello Sam"  /v1/hello/say    "" '{"name":"Sam"}'
post "validation: an empty name is 422"     422 invalid_request /v1/hello/say "" '{}'
post "a user operation, no key: 401"        401 unauthorized /v1/hello/whoami "" ''
post "a user operation, signed in"          200 '"alice"'    /v1/hello/whoami "$ALICE" ''
note "alice has a tenant (acme) and the scope orders:place; the kernel put them in r.Caller:"; note "$body"

section "2. catalog: the store, scopes, and an Internal operation"
post "a user cannot add a product: 403"     403 forbidden    /v1/catalog/add  "$ALICE" '{"id":"book","name":"A book","price":1200}'
post "staff add a product (scope catalog:write)" 200 '"book"' /v1/catalog/add "$STAFF" '{"id":"book","name":"A book","price":1200}'
post "staff add another"                    200 '"pen"'      /v1/catalog/add  "$STAFF" '{"id":"pen","name":"A pen","price":150}'
post "anyone lists the products"            200 '"pen"'      /v1/catalog/list "" ''
post "an Internal operation does not exist from outside: 404" 404 unknown_op /v1/catalog/price "$STAFF" '{"id":"book"}'

section "3. wallet and orders: a typed service, a call between features, the cache, an event"
post "the policy file adds the scope orders:place; bob has no scope: 403" 403 missing_scope /v1/orders/place "$BOB" '{"product":"book"}' -H "Idempotency-Key: x-$RUN"
post "an order needs an Idempotency-Key"    400 idempotency_key_required /v1/orders/place "$ALICE" '{"product":"book"}'
post "an unknown product: 404 from the catalog" 404 not_found /v1/orders/place "$ALICE" '{"product":"nothing"}' -H "Idempotency-Key: y-$RUN"
post "a user cannot add money: 403"         403 forbidden    /v1/wallet/credit "$ALICE" '{"user":"alice","amount":9999}'
post "staff add money to alice's wallet"    200 '"amount"'   /v1/wallet/credit "$STAFF" '{"user":"alice","amount":3000}'
post "alice reads her balance"              200 '"amount"'   /v1/wallet/balance "$ALICE" ''
before="$(field amount)"
post "alice orders a book (wallet debit, store, cache, event)" 200 "\"id\":\"order-$RUN\"" /v1/orders/place "$ALICE" '{"product":"book"}' -H "Idempotency-Key: order-$RUN"
post "the same key again: the same order, no second charge" 200 "\"id\":\"order-$RUN\"" /v1/orders/place "$ALICE" '{"product":"book"}' -H "Idempotency-Key: order-$RUN"
post "the balance fell by 1200 once" 200 "\"amount\":$((before-1200))" /v1/wallet/balance "$ALICE" ''
post "the latest order comes from the cache" 200 "order-$RUN"  /v1/orders/recent "$ALICE" ''
post "only the owner reads an order"        404 not_found    /v1/orders/get   "$BOB" "{\"id\":\"order-$RUN\"}"

section "4. notifier: an event handler that is safe to repeat"
note "The order published order.placed. The notifier handles it once, however often it is delivered."
ok=0; for i in $(seq 1 20); do
  body="$(curl -s -X POST -H "X-Api-Key: $ALICE" "$BASE/v1/notifier/inbox")"
  [ "$(printf '%s' "$body" | grep -o "order-$RUN" | wc -l | tr -d ' ')" = 1 ] && { ok=1; break; }; sleep 1; done
if [ "$ok" = 1 ]; then pass=$((pass+1)); printf '  %sPASS%s  the inbox has one message for the order\n' "$G" "$N"; else failed=$((failed+1)); printf '  %sFAIL%s  the inbox: %s\n' "$R" "$N" "$body"; fi

section "5. reviews: SQL tables and migrations"
post "alice reviews the book"               200 "{}"         /v1/reviews/add  "$ALICE" '{"product":"book","stars":4}'
post "staff review it"                      200 "{}"         /v1/reviews/add  "$STAFF" '{"product":"book","stars":5,"comment":"Very good"}'
post "stars from 1 to 5 only: 422"          422 invalid_request /v1/reviews/add "$ALICE" '{"product":"book","stars":9}'
post "anyone reads them, with the average"  200 '"average":4.5' /v1/reviews/list "" '{"product":"book"}'

section "6. payments: webhooks and callbacks from other systems"
note "A provider that signs: a guard in the kernel checks X-Signature before the handler runs."
sign() { printf '%s.%s' "$1" "$2" | openssl dgst -sha256 -hmac "$WEBHOOK_SECRET" | sed 's/^.* //'; }
post "alice's balance before the top-up" 200 '"amount"' /v1/wallet/balance "$ALICE" ''; before="$(field amount)"
TOP="{\"ref\":\"pay-$RUN\",\"user\":\"alice\",\"amount\":2500}"; TS="$(date +%s)"; SIG="sha256=$(sign "$TS" "$TOP")"
post "a signed top-up"                      200 "{}" /v1/payments/topup "" "$TOP" -H "X-Timestamp: $TS" -H "X-Signature: $SIG"
post "the provider repeats it: still 200"   200 "{}" /v1/payments/topup "" "$TOP" -H "X-Timestamp: $TS" -H "X-Signature: $SIG"
post "credited once"                        200 "\"amount\":$((before+2500))" /v1/wallet/balance "$ALICE" ''; before="$(field amount)"
post "a changed amount: the signature fails (401)" 401 guard_failed /v1/payments/topup "" "{\"ref\":\"pay-$RUN\",\"user\":\"alice\",\"amount\":999999}" -H "X-Timestamp: $TS" -H "X-Signature: $SIG"
post "no signature: 401"                    401 guard_failed /v1/payments/topup "" "$TOP"
note "A provider that cannot sign: it calls back to a URL that the shop made, signed, valid 30 minutes, usable once."
post "alice starts a payment"               200 callback_url /v1/payments/start "$ALICE" '{"amount":700}'
PID="$(text payment_id)"; URL="$(text callback_url | sed 's/\\u0026/\&/g')"
note "callback URL: $URL"
RES="{\"payment_id\":\"$PID\",\"status\":\"success\"}"
post "the operation without the signed query: 401" 401 guard_failed /v1/payments/result "" "$RES"
call "the provider calls the signed URL"    200 "{}" POST "${URL#"$BASE"}" -d "$RES"
call "the same URL again: 409, the handler does not run" 409 already_handled POST "${URL#"$BASE"}" -d "$RES"
post "credited by the callback"             200 "\"amount\":$((before+700))" /v1/wallet/balance "$ALICE" ''

section "7. The operator's controls (admin API, scoped tokens)"
admin "a read token lists the features"     200 '"orders"' GET /admin/features "$OPS"
admin "a read token cannot switch a feature: 403" 403 "" PUT /admin/features/wallet "$OPS" -d '{"enabled":false}'
admin "the catalog of operations, with access, scopes and guards" 200 payments GET /admin/catalog "$OPS"
admin "the policy in force"                 200 orders.place GET /admin/policy "$OPS"
admin "Prometheus metrics"                  200 kernel_ GET /metrics "$OPS"
admin "a flags token switches the wallet off" 200 "" PUT /admin/features/wallet "$FLAGS" -d '{"enabled":false}'
note "With features in another process, a switch reaches them within a moment (a second or two)."; sleep 3
post "orders now fail with 503 from the wallet's switch" 503 feature_disabled /v1/orders/place "$ALICE" '{"product":"pen"}' -H "Idempotency-Key: z-$RUN"
admin "switch it on again"                  200 "" PUT /admin/features/wallet "$FLAGS" -d '{"enabled":true}'; sleep 3
admin "switch orders off for one tenant (acme)" 200 "" PUT /admin/features/orders/tenants/acme "$FLAGS" -d '{"enabled":false}'
post "alice (tenant acme) is refused"       503 feature_disabled /v1/orders/place "$ALICE" '{"product":"pen"}' -H "Idempotency-Key: t-$RUN"
admin "clear the tenant switch"             200 "" PUT /admin/features/orders/tenants/acme "$FLAGS" -d '{"enabled":null}'
post "alice orders a pen again"             200 '"pen"' /v1/orders/place "$ALICE" '{"product":"pen"}' -H "Idempotency-Key: p-$RUN"

section "8. Limits: orders.place is limited per caller (2 a second, bursts of 10)"
got429=0
for i in $(seq 1 14); do
  c="$(curl -s -o /dev/null -w '%{http_code}' -X POST -H "X-Api-Key: $ALICE" -H "Idempotency-Key: r$i-$RUN" -d '{"product":"pen"}' "$BASE/v1/orders/place")"
  [ "$c" = 429 ] && got429=$((got429+1))
done
if [ "$got429" -gt 0 ]; then pass=$((pass+1)); printf '  %sPASS%s  14 quick calls: %d answered 429 rate_limited\n' "$G" "$N" "$got429"; else failed=$((failed+1)); printf '  %sFAIL%s  no call was rate limited\n' "$R" "$N"; fi

printf '\n%s%d passed, %d failed%s\n' "$B" "$pass" "$failed" "$N"
[ "$failed" = 0 ]
