# gopcorn kernel examples

One small shop, built twice. The shop has seven features that go from the simplest
(a public operation) to the most involved (webhooks, SQL, events, typed services).
The two examples run **the same features**; only the program around them differs.

| | `embedded/` | `separate/` |
| --- | --- | --- |
| Where the kernel is | Inside your program (`kernel.New`) | A ready-made kernel that already runs, as **another project** |
| Your program | `embedded/main.go`: the kernel and the features | `separate/app/main.go`: only the features (`client.Run`) |
| Who has the database password | Your program | The kernel project only |
| Settings | Go options | Environment variables of the kernel |
| Start it | `cd embedded && docker compose up --build` | `cd separate/kernel && docker compose up -d --build`, then `cd ../app && docker compose up -d --build` |
| Address | http://localhost:8081 | http://localhost:8082 |

Each example runs on its own with `docker compose`. Postgres, Redis, NATS and Jaeger all run in
Docker; you need only Docker with Compose v2 (and Go 1.27 if you want to run the tests).

```
shop/                      the seven features, and the config files both examples use
  hello catalog wallet orders notifier reviews payments    api/ (the contracts between features)
  config/                  api-keys.yaml, auth.yaml, policy.yaml, admin-tokens.json
embedded/                  main.go + Dockerfile + docker-compose.yml + an integration test
separate/
  kernel/                  Dockerfile + docker-compose.yml: the ready-made kernel and its services
  app/                     main.go + Dockerfile + docker-compose.yml: the features process
scripts/demo.sh            a guided tour; the same script checks both examples
```

## Try it

```sh
make embedded-up        # or: make separate-up
make embedded-demo      # or: make separate-demo   (50 checks, each with a short explanation)
make embedded-down      # or: make separate-down   (stops everything and deletes the data)
```

Or without `make`:

```sh
cd embedded && docker compose up -d --build --wait
../scripts/demo.sh                                  # BASE=http://localhost:8082 for the other example
curl -XPOST localhost:8081/v1/hello/say -d '{"name":"Sam"}'
docker compose down -v
```

A port is busy? `SHOP_PORT=9081 docker compose up -d --build` and `BASE=http://localhost:9081 scripts/demo.sh`.

### The separate example, step by step

The kernel project is the platform: it has Postgres, Redis, NATS, the sign-in config and the
secrets of the guards. It knows nothing about the shop. It waits (up to 10 minutes, and it
restarts itself until a features process comes) and serves requests when the features have joined it.

```sh
cd separate/kernel && docker compose up -d --build     # 1. the kernel is running and waits
cd ../app          && docker compose up -d --build     # 2. the features join it over a Unix socket
curl localhost:8082/readyz                             # 200 after they joined
cd ../app && docker compose down                       # 3. stop the features; the kernel keeps running
```

The only thing the two projects share is a Docker volume, `shop-sockets`, that has the two
sockets. The features project has no database password, no broker address and no webhook secret.
You can deploy a new version of it without touching the kernel, and the features process joins
the kernel again by itself after a kernel restart (try `docker compose restart kernel`).

## What each feature shows

| Feature | What it shows | Where to look |
| --- | --- | --- |
| `hello` | An operation, access levels (`Public`, `User`), `Validate`, a version, the caller | `shop/hello` |
| `catalog` | The key-value store and `InTx`, an operator **scope** (`catalog:write`), an `Internal` operation | `shop/catalog` |
| `wallet` | A **typed service** (`sdk.Provide`) that other features use without importing it, switch-aware calls (`Gated`) | `shop/wallet`, `shop/api` |
| `orders` | `sdk.Require`, a **call to another feature** (`sdk.CallJSON`), the **idempotency key**, the **cache** (`Keys`, Redis), an **event** through the outbox, a **policy file** that adds a scope, a **rate limit** | `shop/orders`, `shop/config/policy.yaml` |
| `notifier` | An event handler that is **safe to repeat** (`sdk.Once`, at-least-once delivery) | `shop/notifier` |
| `reviews` | **SQL** tables with forward-only **migrations**, queries in a transaction | `shop/reviews` |
| `payments` | A **signed webhook** (HMAC with a timestamp), and a **signed callback URL** for a sender that cannot sign (works once) | `shop/payments` |

And around the features, in the kernel (the demo's last sections):

- **Sign-in** from a config file (API keys here; JWT and gateway headers also work) with a tenant and scopes per caller.
- **Scoped admin tokens**: a read token cannot switch a feature, a flags token can.
- **Feature switches**: for everyone, for one tenant, kept in Postgres.
- **Limits**: a rate limit for each caller and operation (shared through Redis), a limit of requests in flight, a timeout, and a circuit breaker.
- **Observability**: Prometheus `/metrics`, the dashboard at `/admin/ui`, the operation catalog at `/admin/catalog`, an audit log, and traces in Jaeger.

## The demo keys

These are public demo values (the config files hold only their hashes). Never use them anywhere that matters.

| Who | Key (header `X-Api-Key`) | Is |
| --- | --- | --- |
| alice | `alice-demo-key-0123456789abcdef` | A user of tenant `acme`, with the scope `orders:place` |
| bob | `bob-demo-key-0123456789abcdefgh` | A user without that scope |
| staff | `staff-demo-key-0123456789abcdef` | An operator with `catalog:write` and `wallet:credit` |

| Admin token (header `Authorization: Bearer ...`) | Scopes |
| --- | --- |
| `ops-demo-token-0123456789` | `read`, `metrics` |
| `flags-demo-token-0123456789` | `read`, `flags:write` |
| `root-demo-token-0123456789` | all (use it to sign in to the dashboard at `/admin/ui`) |

The webhook secret of `payments` is `demo-webhook-secret-0123456789`; the callback secret is `demo-callback-secret-0123456789`.

## Tests

```sh
make test      # shop (the handlers), embedded (every feature on a kernel, in memory), and a build check of the features process
```

`embedded/shop_test.go` runs the shop on a kernel with the real sign-in config and policy file, and
tests access levels, scopes, idempotency, the signed webhook and the one-time callback URL.
The SQL feature needs Postgres, so the Docker stacks (and `scripts/demo.sh`) cover it.

## Notes

- The kernel binary of the separate example is the release `kernel/v1.1.2`; the Dockerfile checks its
  checksum. Change `KERNEL_VERSION` in `separate/kernel/Dockerfile` to use another release.
- Both examples keep the stack open for plain HTTP, with fixed passwords. That is for a demo. For
  production, start from `docs/hardening.md` in the kernel repository: TLS, a separate admin address,
  `KERNEL_ENV=production`, secrets in files.
- With the features in another process, a feature switch reaches them within a second or two, and
  a typed call between two features needs both in the same process (here they are).
