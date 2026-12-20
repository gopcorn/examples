# github.com/gopcorn/examples/shop

A project on the [gopcorn kernel](https://github.com/gopcorn/kernel).

Your features run in their own process (cmd/features). They talk to the
ready-made kernel over a Unix socket. The kernel keeps the database password,
the broker address and the sign-in settings. Your code does not.

## Run it

Install the ready-made kernel once:

    go install github.com/gopcorn/kernel/cmd/kernel@latest

Start the kernel and your features together:

    kernelctl dev

    curl -XPOST localhost:8080/v1/hello/say -d '{"name":"world"}'
    curl localhost:8080/readyz

The admin API is at http://localhost:8080/admin. In development the admin
token is change-me-please-0123. The dashboard is a separate service:
github.com/gopcorn/dashboard.

Settings of the kernel (database, cache, events, sign-in, limits) are
environment variables. Copy kernel.env.example to kernel.env and set what you
need. kernelctl dev reads it.

## Add a feature

    kernelctl new feature orders
    go test ./...

Each feature is a package under features/ that imports only
github.com/gopcorn/kernel/sdk. Only cmd/features imports the client.

## Run it without kernelctl

    kernel -socket /tmp/shop.sock &
    KERNEL_SOCKET=/tmp/shop.sock FEATURES_SOCKET=/tmp/shop-features.sock go run ./cmd/features

You can start the two programs in any order. If the kernel restarts, the features process joins it again by itself.
You can deploy a new version of the features process while the kernel runs.

## Control it while it runs

    export KERNEL_ADMIN_TOKEN=change-me-please-0123
    kernelctl features
    kernelctl features off hello
    kernelctl features percent hello 10
    kernelctl features tenant hello acme off

Set KERNEL_FLAGS_FILE=flags.json so switches survive a restart.

## Sign-in

Without KERNEL_AUTH_CONFIG everyone is anonymous and only Public operations
work. Copy auth.example.yaml, keep the providers you use, check it, and set
KERNEL_AUTH_CONFIG in kernel.env:

    cp auth.example.yaml auth.yaml
    kernelctl auth check auth.yaml

## What a features process cannot do

- Typed calls (sdk.Provide, sdk.Require) work only between features in the
  same process. Use h.Call or sdk.CallJSON between processes.
- SQL runs on the kernel, on the transaction's own connection. A query sends
  at most 10,000 rows.

Read the documentation at https://gopcorn.github.io for sign-in, storage, events and the settings.
