// features/digest/digest.go

// Package digest counts, once in a while, how many times it ran. It shows a
// runner: code that runs for as long as the process lives.
package digest

import (
	"context"
	"encoding/binary"
	"log/slog"
	"time"

	"github.com/gopcorn/kernel/sdk"
)

// Config is the section features.digest of the config file.
type Config struct {
	Interval time.Duration `yaml:"interval"` // how often the digest runs; default 10s
}

type runsResponse struct {
	Runs uint64 `json:"runs"`
}

// Feature is what the kernel loads. It is also a sdk.Runner.
type Feature struct {
	h   sdk.Host
	log *slog.Logger
	cfg Config
}

func (*Feature) Name() string { return "digest" }

// RunnerSpec makes the runner exclusive: with several kernels, one runs it.
func (*Feature) RunnerSpec() sdk.RunnerSpec {
	return sdk.RunnerSpec{Exclusive: true, RequireReady: true}
}

func (f *Feature) Init(h sdk.Host) error {
	f.h, f.cfg = h, Config{Interval: 10 * time.Second}
	f.log = h.Log().With("feature", "digest")
	if err := h.Config(&f.cfg); err != nil {
		return err
	}
	h.Handle(sdk.Op{
		Name:     "runs",
		Access:   sdk.Public,
		Response: runsResponse{},
		Handle: sdk.JSON(func(ctx context.Context, _ sdk.Request, _ struct{}) (runsResponse, error) {
			return runsResponse{Runs: f.runs(ctx)}, nil
		}),
	})
	return nil
}

func (f *Feature) runs(ctx context.Context) uint64 {
	v, err := f.h.Store().Get(ctx, "runs")
	if err != nil || len(v) != 8 {
		return 0
	}
	return binary.BigEndian.Uint64(v)
}

// Run counts one run every interval, until the kernel cancels ctx.
func (f *Feature) Run(ctx context.Context) error {
	return sdk.Every(f.cfg.Interval, func(ctx context.Context) error {
		b := make([]byte, 8)
		binary.BigEndian.PutUint64(b, f.runs(ctx)+1)
		f.log.InfoContext(ctx, "digest ran", "runs", f.runs(ctx)+1)
		return f.h.Store().Put(ctx, "runs", b)
	}, func(err error) { f.log.Error("digest failed", "err", err) }).Run(ctx)
}
