# github.com/gopcorn/examples/shop

A project on the [gopcorn kernel](https://github.com/gopcorn/kernel).

> This project follows the tutorial on [https://gopcorn.github.io/](https://gopcorn.github.io/)

## Admin tokens

<!-- added with update v1.9.0 -->
The kernel reads its admin tokens from the JSON file in `KERNEL_ADMIN_TOKENS_FILE`. Each token has a name, scopes and an optional expiry date. Copy `admin-tokens.example.json` to `admin-tokens.json`, put your own tokens in it and set `KERNEL_ADMIN_TOKENS_FILE=admin-tokens.json` in `kernel.env`. When you set no file, `kernelctl dev` makes a temporary file with the development token `change-me-please-0123`.

kernelctl sends the token in `KERNELCTL_TOKEN`:

    export KERNELCTL_TOKEN=change-me-please-0123
    kernelctl features

## Feature logs on the dashboard

The features run in their own process, so their log lines do not go through the kernel. `internal/featurelog` keeps the newest 2,000 lines and serves them on `GET /admin/logs`. Set `FEATURES_LOG_ADDR` and `FEATURES_LOG_TOKEN` (see `kernel.env.example`), then name the address in the kernels file of the dashboard (v1.3.0 or later):

    kernels:
      - name: shop
        url: http://host.docker.internal:8080
        insecure_plain_http: true   # development only
        token: change-me-please-0123
        feature_logs:
          - url: http://host.docker.internal:9191
            token: change-me-feature-logs-0123

## Three ways to query

`features/reviews/summary.go` uses sqlc, Bun and SQL by hand in one `sdk.InSQL` transaction. `internal/kdb` has the two small adapters. After a change to `queries.sql` or a new migration, run `sqlc generate` (v1.31 or later) and commit `features/reviews/reviewsdb`.

> **WARNING:** In a features process, a `uuid` or `jsonb` column gives wrong text and no error. Cast it in the query: `id::text`, `meta::text`.

To run the SQL tests, set `SHOP_TEST_DATABASE_URL` to an empty Postgres database.

## Capabilities

| Capability | Where | Added with |
| --- | --- | --- |
| Kernel and features process in containers | `Dockerfile.kernel`, `Dockerfile.features`, `compose.yaml` (profile `docker`) | v1.8.0 |
| Kernel mode, log buffer and log file | `kernel.env.example` (`KERNEL_ENV`, `KERNEL_LOG_*`) | v1.8.0 |
| Admin tokens file with scopes and expiry | `admin-tokens.example.json`, `kernel.env.example`, `compose.yaml` (`KERNEL_ADMIN_TOKENS_FILE`) | v1.9.0 |
| Size of the Postgres pool | `kernel.env.example` (`KERNEL_DB_MAX_CONNS`) | v1.9.3 |
| Log lines of the features on the dashboard | `internal/featurelog`, `cmd/features/main.go` | dashboard v1.3.0 |
| sqlc and the Bun ORM beside SQL by hand | `internal/kdb`, `sqlc.yaml`, `features/reviews/summary.go` | sdk v1.4.0 |
