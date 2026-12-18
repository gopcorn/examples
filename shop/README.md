# shop: the seven features

A Go module (`github.com/gopcorn/examples/shop`) that both examples run. Every feature imports only the
`sdk` module of the kernel (and the small contracts in `api/`), so the same code runs in an embedded
kernel and in a separate features process.

`shop.Features()` returns them all. From the simplest to the most involved:

| Feature | Operations | What it shows |
| --- | --- | --- |
| `hello` | `say`, `whoami` | Access levels, `Validate`, the caller, a version |
| `catalog` | `add`, `list`, `get`, `price` | The store and `InTx`, a scope for operators, an `Internal` operation |
| `wallet` | `credit`, `balance` | A typed service (`sdk.Provide`), scopes, switch-aware calls (`Gated`) |
| `orders` | `place`, `recent`, `get` | `sdk.Require`, `sdk.CallJSON`, idempotency keys, the cache, events |
| `notifier` | `inbox` | An event handler that is safe to repeat (`sdk.Once`) |
| `reviews` | `add`, `list` | SQL migrations and queries |
| `payments` | `topup`, `start`, `result` | A signed webhook, and a signed callback URL that works once |

- `api/`: the contracts between features (`Wallet`, the `order.placed` event). A feature never imports another feature.
- `config/`: the sign-in keys, the sign-in config, the policy file and the admin tokens that both examples mount.
- `shop_test.go`: tests of the handlers on the fake host (`go test -race ./...`). The tests of the whole shop on a kernel are in [`../embedded`](../embedded/).

Add a feature here, list it in `features.go`, and both examples run it.
