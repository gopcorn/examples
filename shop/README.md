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
token is change-me-please-0123. (Before kernel v1.7.0 the kernel also served a
page at /admin/ui. It is gone: use the dashboard, below.)

Settings of the kernel (database, cache, events, sign-in, limits) are
environment variables. Copy kernel.env.example to kernel.env and set what you
need. kernelctl dev reads it.

## Watch it in the dashboard

<!-- added with update v1.7.0 -->
The dashboard is a separate service that shows one kernel or a whole fleet, live,
and sends changes to the kernels that you choose. It needs kernel v1.7.0 or later.

    docker compose --profile dashboard up -d --wait
    open http://localhost:8090

Sign in as admin with change-me-please-0123. The dashboard asks for a new password at
once. dashboard-kernels.yaml tells it about the kernel on localhost:8080 (the one that
kernelctl dev starts, with the development admin token). Add more kernels to the file to
see a fleet. For production use mutual TLS and a token for each kernel: see
https://gopcorn.github.io/dashboard/.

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
