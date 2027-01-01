// Package featurelog keeps the newest log lines of this features process and
// serves them on GET /admin/logs, in the same shape as the kernel does. The
// dashboard (v1.3.0 or later) reads them with feature_logs in its kernels file.
package featurelog

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/gopcorn/kernel/adapters/logging"
	"github.com/gopcorn/kernel/kernel"
)

// Start returns the logger for client.Config.Log. It reads the level and the
// format from KERNEL_LOG_*, and these settings of its own:
//
//	FEATURES_LOG_FILE          write to this file, never to the file of the kernel
//	FEATURES_LOG_ADDR          serve the lines here; empty means do not serve them
//	FEATURES_LOG_TOKEN         the token that the dashboard sends (16 characters or more)
//	FEATURES_LOG_TLS_CERT/_KEY serve HTTPS; without them it is plain HTTP, for development
func Start(getenv func(string) string) (*slog.Logger, error) {
	var cfg logging.Config
	if err := cfg.ApplyEnv(getenv); err != nil {
		return nil, err
	}
	// Two processes must not rotate one file, and the audit log belongs to the kernel.
	cfg.AuditFile, cfg.File.Path = "", getenv("FEATURES_LOG_FILE")
	switch {
	case cfg.File.Path != "":
		cfg.Output = "both"
	case cfg.Output == "file" || cfg.Output == "both":
		cfg.Output = "stderr"
	}
	lg, err := logging.New(cfg, os.Stdout, os.Stderr)
	if err != nil {
		return nil, err
	}
	addr, token := getenv("FEATURES_LOG_ADDR"), getenv("FEATURES_LOG_TOKEN")
	if addr == "" {
		slog.SetDefault(lg.Logger)
		return lg.Logger, nil
	}
	if len(token) < 16 {
		return nil, errors.New("FEATURES_LOG_TOKEN needs 16 characters or more")
	}
	cert, key := getenv("FEATURES_LOG_TLS_CERT"), getenv("FEATURES_LOG_TLS_KEY")
	if (cert == "") != (key == "") {
		return nil, errors.New("FEATURES_LOG_TLS_CERT and FEATURES_LOG_TLS_KEY go together")
	}

	buf := kernel.NewLogBuffer(2000)
	log := slog.New(buf.Handler(lg.Handler(), lg.Mask)) // masks passwords and tokens
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("FEATURES_LOG_ADDR: %w", err)
	}
	srv := &http.Server{Handler: handler(buf, lg.Logger, token), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if cert != "" {
			err = srv.ServeTLS(lis, cert, key)
		} else {
			err = srv.Serve(lis)
		}
		log.Error("the feature log server stopped", "err", err)
	}()
	slog.SetDefault(log) // the sdk logs handler errors with slog.Default()
	return log, nil
}

// handler serves only GET /admin/logs. The kernel in it has no features: it
// lends its log route and its token check.
func handler(buf *kernel.LogBuffer, log *slog.Logger, token string) http.Handler {
	k := kernel.New(kernel.WithLogger(log), kernel.WithLogBuffers(buf),
		kernel.WithAdminTokens(kernel.AdminToken{Name: "dashboard", Token: token, Scopes: []string{"log:read"}}))
	mux := http.NewServeMux()
	mux.Handle("GET /admin/logs", k.AdminHandler())
	return mux
}
