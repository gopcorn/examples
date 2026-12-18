# The features project

The seven features of the shop in their own process (`main.go`, `client.Run`). The kernel is another
project that already runs: start [`../kernel`](../kernel/) first.

```sh
docker compose up -d --build     # the features join the kernel over the socket in the volume shop-sockets
docker compose down              # stop them; the kernel keeps running
```

- It needs only the sockets (`KERNEL_SOCKET`, `FEATURES_SOCKET`), the callback secret and the public address (to make callback URLs).
- Store, cache, events and SQL go back through the kernel, so this process has no database password or broker address.
- The features process joins the kernel again by itself after a kernel restart.
- `restart: unless-stopped` keeps it running; a new image of it can replace the old one without a new kernel.
