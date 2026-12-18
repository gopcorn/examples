# Embedded example: the kernel inside your program

One Go program (`main.go`) has the kernel and the seven features of the shop. It keeps the data in
Postgres, the cache and the shared rate limits in Redis, sends events through NATS, and sends traces
to Jaeger. Everything runs in Docker.

## Run it

```sh
docker compose up -d --build --wait      # Postgres, Redis, NATS, Jaeger and the shop
../scripts/demo.sh                       # the guided tour: 50 checks
docker compose down -v                   # stop and delete the data
```

- The shop: http://localhost:8081 (`SHOP_PORT` changes it; then run the tour with `BASE=http://localhost:<port>`).
- Traces: http://localhost:16686. Dashboard: http://localhost:8081/admin/ui (token `root-demo-token-0123456789`).

## What is here

| File | What it is |
| --- | --- |
| `main.go` | The program. Each `kernel.With...` option does what an environment variable does for the ready-made kernel: storage, flags and outbox (Postgres), cache, rate backend and callback record (Redis), events (NATS), tracing, sign-in, admin tokens, policy file, rate limits, an audit sink of your own. |
| `shop_test.go` | Runs every feature except `reviews` (it needs Postgres) on one kernel in memory, with the real sign-in config and policy file. Tests access levels, scopes, idempotency, the signed webhook and the one-time callback URL. Run it with `go test -race ./...`. |
| `Dockerfile` | Builds `main.go` with the features of `../shop` (the build context is the folder above). |
| `docker-compose.yml` | The services and the settings of the program (environment variables). |

## When to choose it

Use the embedded kernel when the settings of the ready-made kernel cannot give you what you need: your
own sign-in code (`kernel.WithAuthenticate`), your own audit sink, tracer or readiness checks, or one
binary to deploy. Otherwise prefer the [separate example](../separate/), where a kernel update is a new
binary and your code does not change.

The features are the same in both examples: see [`../shop`](../shop/).
