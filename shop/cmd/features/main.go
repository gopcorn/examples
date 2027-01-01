// cmd/features/main.go

// Command features runs this project's features in their own process and
// connects them to the ready-made kernel over a Unix socket.
package main

import (
	"context"
	_ "embed"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gopcorn/kernel/adapters/temporal"
	"github.com/gopcorn/kernel/client"
	"github.com/gopcorn/kernel/kernel/config"

	"github.com/gopcorn/examples/shop/features/catalog"
	"github.com/gopcorn/examples/shop/features/digest"
	"github.com/gopcorn/examples/shop/features/fulfil"
	"github.com/gopcorn/examples/shop/features/hello"
	"github.com/gopcorn/examples/shop/features/notifier"
	"github.com/gopcorn/examples/shop/features/orders"
	"github.com/gopcorn/examples/shop/features/payments"
	"github.com/gopcorn/examples/shop/features/reviews"
	"github.com/gopcorn/examples/shop/features/wallet"
	"github.com/gopcorn/examples/shop/internal/featurelog"
	// kernelctl:imports
)

// features.yaml is compiled into the binary. It holds one section for each
// feature (read with h.Config). A file named by FEATURES_CONFIG and FEATURE_*
// environment variables are layers on top of it. Keep secrets out of it: use
// the _env or _file form of a key.
//
//go:embed features.yaml
var featuresYAML []byte

func loadConfig() *config.Config {
	sources := []config.Source{config.Embedded("features.yaml", featuresYAML)}
	if path := os.Getenv("FEATURES_CONFIG"); path != "" {
		s, err := config.File(path)
		if err != nil {
			log.Fatal(err)
		}
		sources = append(sources, s)
	}
	c, err := config.Load(append(sources, config.FromEnv(os.Environ()))...)
	if err != nil {
		log.Fatal(err)
	}
	if err := c.RefuseLiterals(); err != nil {
		log.Fatal(err)
	}
	return c
}

func main() {
	// The log lines of the features, also for the dashboard (see internal/featurelog).
	logger, err := featurelog.Start(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}
	cfg := client.Config{
		Log:           logger,
		FeatureConfig: loadConfig().Feature,
		KernelSocket:  os.Getenv("KERNEL_SOCKET"),   // where the kernel listens
		OwnSocket:     os.Getenv("FEATURES_SOCKET"), // where the kernel reaches this process
		// A secret that the kernel asks for (KERNEL_SOCKET_TOKEN_FILE on the kernel). Empty means none.
		SocketSecretFile: os.Getenv("KERNEL_SOCKET_TOKEN_FILE"),
	}
	if cfg.KernelSocket == "" || cfg.OwnSocket == "" {
		log.Fatal("set KERNEL_SOCKET and FEATURES_SOCKET (kernelctl dev sets them for you)")
	}

	// ******* TEMPORAL
	var tcfg temporal.Config
	if err := tcfg.ApplyEnv(os.Getenv); err != nil {
		log.Fatal(err)
	}
	cfg.Workflows = temporal.New(tcfg, nil)
	// *******

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err = client.Run(ctx, cfg,
		hello.Feature{},
		orders.Feature{},
		catalog.Feature{},
		reviews.Feature{},
		wallet.Feature{},
		notifier.Feature{},
		payments.Feature{},
		&digest.Feature{},
		fulfil.Feature{},
		// kernelctl:features
	)
	if err != nil {
		log.Fatal(err)
	}
}
