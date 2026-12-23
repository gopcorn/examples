# github.com/gopcorn/examples/shop

A project on the [gopcorn kernel](https://github.com/gopcorn/kernel).

> This project follows the tutorial on [https://gopcorn.github.io/](https://gopcorn.github.io/)

## Admin tokens

<!-- added with update v1.9.0 -->
The kernel reads its admin tokens from the JSON file in `KERNEL_ADMIN_TOKENS_FILE`. Each token has a name, scopes and an optional expiry date. Copy `admin-tokens.example.json` to `admin-tokens.json`, put your own tokens in it and set `KERNEL_ADMIN_TOKENS_FILE=admin-tokens.json` in `kernel.env`. When you set no file, `kernelctl dev` makes a temporary file with the development token `change-me-please-0123`.

kernelctl sends the token in `KERNELCTL_TOKEN`:

    export KERNELCTL_TOKEN=change-me-please-0123
    kernelctl features

## Capabilities

| Capability | Where | Added with |
| --- | --- | --- |
| Kernel and features process in containers | `Dockerfile.kernel`, `Dockerfile.features`, `compose.yaml` (profile `docker`) | v1.8.0 |
| Kernel mode, log buffer and log file | `kernel.env.example` (`KERNEL_ENV`, `KERNEL_LOG_*`) | v1.8.0 |
| Admin tokens file with scopes and expiry | `admin-tokens.example.json`, `kernel.env.example`, `compose.yaml` (`KERNEL_ADMIN_TOKENS_FILE`) | v1.9.0 |
