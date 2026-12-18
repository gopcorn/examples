# Separate example: a kernel that already runs, and the features that join it

Two projects, each with its own `docker-compose.yml`:

| Project | What it is |
| --- | --- |
| [`kernel/`](kernel/) | The platform: the ready-made kernel binary and its services (Postgres, Redis, NATS, Jaeger). It has the database password, the sign-in settings and the secrets of the guards. It knows nothing about the shop. |
| [`app/`](app/) | The seven features of the shop in their own process. It has no database password, no broker address and no webhook secret. |

They share one thing: a Docker volume named `shop-sockets` that holds two Unix sockets.

## Run it

```sh
cd kernel && docker compose up -d --build   # 1. the kernel runs and waits for a features process
cd ../app && docker compose up -d --build   # 2. the features join it
../../scripts/demo.sh                       # BASE=http://localhost:8082 ../../scripts/demo.sh
cd ../app && docker compose down            # 3. stop the features; the kernel keeps running
cd ../kernel && docker compose down -v      # 4. stop the kernel and delete the data
```

The shop answers on http://localhost:8082 (`SHOP_PORT`). The kernel serves requests only after the features
have joined it: `/readyz` answers 200 then.

## What you can try

- `docker compose restart kernel` in `kernel/`: the features process joins the new kernel by itself.
- `docker compose down && docker compose up -d` in `app/`: a new version of the features joins the running kernel.
- Compare [`app/main.go`](app/main.go) with [`../embedded/main.go`](../embedded/main.go): the same features, a very different program.
