package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolve_ExplicitFlag(t *testing.T) {
	cfg, err := Resolve("/tmp/custom-dir")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.DataDir != "/tmp/custom-dir" {
		t.Errorf("expected /tmp/custom-dir, got %q", cfg.DataDir)
	}
}

func TestResolve_XDGDataHome(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "/tmp/xdg-data")
	cfg, err := Resolve("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join("/tmp/xdg-data", "job-assassin")
	if cfg.DataDir != want {
		t.Errorf("expected %q, got %q", want, cfg.DataDir)
	}
}

func TestResolve_Default(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "")
	cfg, err := Resolve("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	home, _ := os.UserHomeDir()
	want := filepath.Join(home, ".local", "share", "job-assassin")
	if cfg.DataDir != want {
		t.Errorf("expected %q, got %q", want, cfg.DataDir)
	}
}
