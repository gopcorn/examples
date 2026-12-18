// Command embedded runs the shop with the kernel built into this program.
//
// One binary has the kernel and the seven features of the shop. It keeps the
// data in Postgres, the cache in Redis, and sends the events through NATS. It is
// set with environment variables (see docker-compose.yml), and everything that
// the ready-made kernel does with settings is done here with Go options.
//
// The features come from github.com/gopcorn/examples/shop. The other example,
// "separate", runs the same features in a process next to a ready-made kernel.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gopcorn/kernel/adapters/broker"
	"github.com/gopcorn/kernel/adapters/nats"
	"github.com/gopcorn/kernel/adapters/otel"
	"github.com/gopcorn/kernel/adapters/postgres"
	"github.com/gopcorn/kernel/adapters/redis"
	"github.com/gopcorn/kernel/kernel"
	"github.com/gopcorn/kernel/kernel/auth"

	"github.com/gopcorn/examples/shop"
)

func main() {
	log.SetFlags(0)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	opts := []kernel.Option{
		kernel.WithLogger(logger),
		kernel.WithTimeout(5 * time.Second),
		kernel.WithMaxInFlight(500),
		kernel.WithCircuitBreaker(kernel.CircuitBreaker{}),
		kernel.WithAuditSink(auditSink{}), // your own sink: the stock kernel writes a file
		kernel.WithRateLimits(rateLimits()),
	}

	// Admin tokens, each with its own scopes, from a file.
	if path := os.Getenv("KERNEL_ADMIN_TOKENS_FILE"); path != "" {
		opts = append(opts, kernel.WithAdminTokens(loadAdminTokens(path)...))
	}
	// A policy file makes operations stricter without a code change.
	if path := os.Getenv("KERNEL_POLICY_FILE"); path != "" {
		opts = append(opts, kernel.WithPolicyFile(path))
	}
	// Sign-in from a config file. In your own program you can also give
	// kernel.WithAuthenticate a function of your own, for example one that
	// looks a session up in a table.
	if path := os.Getenv("KERNEL_AUTH_CONFIG"); path != "" {
		chain := loadSignIn(path)
		opts = append(opts, kernel.WithAuthenticate(chain.Authenticate), kernel.WithMetrics(chain),
			kernel.WithProtectedHeaders(chain.CredentialHeaders()...)) // no feature can read a key
	} else {
		log.Print("KERNEL_AUTH_CONFIG is not set: everyone is anonymous, so only Public operations work")
	}

	// Postgres: the data of each feature (its own schema and role), the SQL
	// migrations, the on/off switches, and an outbox for events.
	var outbox *postgres.Outbox
	if url := os.Getenv("DATABASE_URL"); url != "" {
		pool, err := postgres.Open(ctx, url, 10)
		must(err)
		defer pool.Close()
		store := postgres.New(pool)
		flags := postgres.NewFlags(store)
		must(flags.Setup(ctx))
		must(store.SetupOutbox(ctx)) // an event is saved with the data of its request
		outbox = postgres.NewOutbox(store, logger)
		opts = append(opts,
			kernel.WithStorage(store),
			kernel.WithBus(outbox),
			kernel.WithFlagStore(flags),
			kernel.WithReadinessCheck("postgres", func(ctx context.Context) error { return pool.Ping(ctx) }),
		)
	}

	// Redis: the cache, the rate limits shared by all kernels, and the record
	// of used callback URLs shared by all kernels.
	if url := os.Getenv("REDIS_URL"); url != "" {
		rdb, err := redis.Open(url)
		must(err)
		defer rdb.Close()
		opts = append(opts,
			kernel.WithCache(redis.New(rdb)),
			kernel.WithRateBackend(redis.NewRateLimiter(rdb)),
			kernel.WithReplayStore(redis.NewReplayStore(rdb)), // added with update v1.1.0
			kernel.WithReadinessCheck("redis", func(ctx context.Context) error { return rdb.Ping(ctx).Err() }),
		)
	}

	// NATS: events go to other programs too. The outbox hands each event to
	// NATS and keeps it until NATS confirms.
	if url := os.Getenv("NATS_URL"); url != "" && outbox != nil {
		b, err := nats.Open(ctx, url, logger)
		must(err)
		defer b.Close()
		bus := broker.NewBus(ctx, outbox, b, broker.Options{Group: "shop", Log: logger})
		outbox.SetSink(bus.Relay)
		opts = append(opts, kernel.WithBus(bus))
	}
	if outbox != nil {
		go outbox.Run(ctx, time.Second)
	}

	// Traces go to an OpenTelemetry collector (Jaeger in docker-compose.yml).
	if endpoint := strings.TrimPrefix(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"), "http://"); endpoint != "" {
		tracer, flush, err := otel.Setup(ctx, "shop-embedded", endpoint, true)
		must(err)
		defer flush(context.Background())
		opts = append(opts, kernel.WithTracer(tracer))
	}

	k := kernel.New(opts...)
	for _, f := range shop.Features() {
		must(k.Use(f))
	}
	must(k.Start()) // calls Provide and Init on every feature, then seals the kernel

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	srv := k.Server(addr)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()
	log.Printf("embedded kernel listening on %s", addr)

	<-ctx.Done()
	k.Drain() // /readyz now says "not ready"; running requests finish
	sctx, done := context.WithTimeout(context.Background(), 15*time.Second)
	defer done()
	_ = srv.Shutdown(sctx)
}

// rateLimits: each caller may call each operation 20 times a second, with
// bursts of 40; orders.place is slower (2 a second, bursts of 10); each tenant has a quota of its own.
func rateLimits() kernel.RateLimits {
	return kernel.RateLimits{
		Default: kernel.RateRule{PerSecond: envFloat("RATE_PER_SECOND", 20), Burst: 40},
		Ops:     map[string]kernel.RateRule{"orders.place": {PerSecond: envFloat("ORDERS_PER_SECOND", 2), Burst: 10}},
	}
}

func envFloat(name string, def float64) float64 {
	if v, err := strconv.ParseFloat(os.Getenv(name), 64); err == nil {
		return v
	}
	return def
}

// loadAdminTokens reads a JSON list of admin tokens:
//
//	[{"name": "ops", "token": "...", "scopes": ["read", "metrics"]}]
func loadAdminTokens(path string) []kernel.AdminToken {
	data, err := os.ReadFile(path)
	must(err)
	var tokens []kernel.AdminToken
	must(json.Unmarshal(data, &tokens))
	for _, t := range tokens {
		if t.Name == "" || len(t.Token) < 16 {
			log.Fatalf("%s: each token needs a name and 16 characters or more", path)
		}
	}
	return tokens
}

// loadSignIn builds the sign-in chain. A mistake in the config stops the
// program rather than letting callers in. SIGHUP reads the API keys again.
func loadSignIn(path string) *auth.Chain {
	cfg, err := auth.LoadFile(path)
	must(err)
	chain, err := auth.New(cfg)
	must(err)
	chain.Start(context.Background())
	log.Printf("sign-in providers: %v", chain.Names())
	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	go func() {
		for range hup {
			if err := chain.Reload(); err != nil {
				log.Printf("sign-in reload failed, old keys kept: %v", err)
			}
		}
	}()
	return chain
}

// auditSink writes each audit event as a JSON line on standard output.
type auditSink struct{}

func (auditSink) Record(_ context.Context, e kernel.AuditEvent) {
	line, _ := json.Marshal(map[string]any{"audit": true, "time": e.Time, "actor": e.Actor, "action": e.Action,
		"feature": e.Feature, "outcome": e.Outcome, "request_id": e.RequestID, "remote": e.Remote, "detail": e.Detail})
	os.Stdout.Write(append(line, '\n'))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
