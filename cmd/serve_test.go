package cmd

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newNopLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestRun_InvalidDataDir_ReturnsError(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("skipping: running as root, permission checks don't apply")
	}
	parent := t.TempDir()
	if err := os.Chmod(parent, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o755) })

	unwritable := filepath.Join(parent, "no-write")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	err := run(unwritable, newNopLogger())
	if err == nil {
		t.Error("expected error for unwritable data dir, got nil")
	}
}

func TestRun_InvalidServerHCL_ReturnsError(t *testing.T) {
	xdgCfg := t.TempDir()
	cfgDir := filepath.Join(xdgCfg, "job-assassin")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "server.hcl"), []byte(`listen { address = "not-an-ip" }`), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("XDG_CONFIG_HOME", xdgCfg)
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	err := run("", newNopLogger())
	if err == nil {
		t.Error("expected error for invalid server.hcl, got nil")
	}
	if !strings.Contains(err.Error(), "not a valid IP address") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestRun_TLSGenerationError_ReturnsError(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("skipping: running as root, permission checks don't apply")
	}
	xdgCfg := t.TempDir()
	cfgDir := filepath.Join(xdgCfg, "job-assassin")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	tlsDir := filepath.Join(cfgDir, "tls")
	if err := os.MkdirAll(filepath.Join(tlsDir, "root.pem"), 0o755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("XDG_CONFIG_HOME", xdgCfg)
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	err := run("", newNopLogger())
	if err == nil {
		t.Error("expected error when TLS generation fails, got nil")
	}
	if !strings.Contains(err.Error(), "TLS") {
		t.Errorf("unexpected error: %v", err)
	}
}
