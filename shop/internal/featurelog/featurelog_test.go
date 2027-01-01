package featurelog

import (
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestServesMaskedLines(t *testing.T) {
	old := slog.Default()
	t.Cleanup(func() { slog.SetDefault(old) })
	const addr, token = "127.0.0.1:39191", "a-long-test-token-0123"
	log, err := Start(env(map[string]string{"FEATURES_LOG_ADDR": addr, "FEATURES_LOG_TOKEN": token}))
	if err != nil {
		t.Fatal(err)
	}
	log.With("feature", "reviews").Info("saved", "password", "hunter2")
	get := func(path, tok string) (int, string) {
		req, _ := http.NewRequest("GET", "http://"+addr+path, nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	code, body := get("/admin/logs", token)
	if code != 200 || !strings.Contains(body, `"msg":"saved"`) || !strings.Contains(body, `"feature":"reviews"`) || strings.Contains(body, "hunter2") {
		t.Errorf("%d %s", code, body)
	}
	if code, _ := get("/admin/logs", "wrong-token-0123456"); code != 401 {
		t.Errorf("a wrong token: %d, want 401", code)
	}
	if code, _ := get("/admin/info", token); code != 404 {
		t.Errorf("another admin route: %d, want 404", code)
	}
}

func TestSettings(t *testing.T) {
	old := slog.Default()
	t.Cleanup(func() { slog.SetDefault(old) })
	for name, m := range map[string]map[string]string{
		"no token":  {"FEATURES_LOG_ADDR": "127.0.0.1:0"},
		"half TLS":  {"FEATURES_LOG_ADDR": "127.0.0.1:0", "FEATURES_LOG_TOKEN": "a-long-test-token-0123", "FEATURES_LOG_TLS_CERT": "c.pem"},
		"bad level": {"KERNEL_LOG_LEVEL": "loud"},
	} {
		if _, err := Start(env(m)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	// The files of the kernel stay alone.
	dir := t.TempDir()
	kernelLog, audit := filepath.Join(dir, "kernel.log"), filepath.Join(dir, "audit.log")
	log, err := Start(env(map[string]string{"KERNEL_LOG_OUTPUT": "file", "KERNEL_LOG_FILE": kernelLog, "KERNEL_AUDIT_LOG": audit}))
	if err != nil {
		t.Fatal(err)
	}
	log.Info("to stderr")
	for _, f := range []string{kernelLog, audit} {
		if _, err := os.Stat(f); err == nil {
			t.Errorf("the features process made %s", f)
		}
	}
}
