# The kernel project

The ready-made kernel and its services, in Docker. It is set only with environment variables
(`docker-compose.yml`).

```sh
docker compose up -d --build     # start this project first; the kernel waits for the features
docker compose down -v           # stop and delete the data
```

- The kernel binary is the GitHub release `kernel/v${KERNEL_VERSION}` (see the `Dockerfile`); its checksum is checked.
- `-wait 10m` and `restart: unless-stopped`: the kernel waits for the first features process and starts again until one comes.
- The settings: `DATABASE_URL`, `REDIS_URL`, `NATS_URL`, `OTEL_EXPORTER_OTLP_ENDPOINT`, `KERNEL_AUTH_CONFIG`, `KERNEL_POLICY_FILE`,
  `KERNEL_ADMIN_TOKENS_FILE`, `KERNEL_AUDIT_LOG`, `KERNEL_RATE_LIMIT`, `KERNEL_RATE_LIMIT_OPS`, `KERNEL_RATE_LIMIT_SCOPE`,
  `KERNEL_CALLBACK_REPLAY`, and the secrets of the two payment guards.
- The config files are the ones in [`../../shop/config`](../../shop/config/), mounted read-only at `/config`.
- Ports: the shop on http://localhost:8082, Jaeger on http://localhost:16687.
