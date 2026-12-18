// Command features runs the seven features of the shop in their own process.
//
// The kernel is another project, and it is already running: it has the database
// password, the broker address, the sign-in settings and the secrets of the guards.
// This program has none of them. It says hello to the kernel on a Unix socket, and
// the kernel then sends it the requests for these features. Store, cache, events
// and SQL go back through the kernel.
//
// The features are the ones of the "embedded" example: github.com/gopcorn/examples/shop.
// Only the program around them differs. Compare it with ../../embedded/main.go.
package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/gopcorn/kernel/client"

	"github.com/gopcorn/examples/shop"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Run blocks until the context ends. It says hello for each feature, serves the
	// kernel's requests, and joins the kernel again by itself after a kernel restart.
	err := client.Run(ctx, client.Config{
		KernelSocket: os.Getenv("KERNEL_SOCKET"),   // the socket of the kernel
		OwnSocket:    os.Getenv("FEATURES_SOCKET"), // the socket of this process
		Name:         "shop-features",
		Log:          logger,
	}, shop.Features()...)
	if err != nil {
		log.Fatal(err)
	}
}
