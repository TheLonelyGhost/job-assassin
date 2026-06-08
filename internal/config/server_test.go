package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeHCL(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "server.hcl"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestParseServerConfig_Absent(t *testing.T) {
	dir := t.TempDir()
	cfg, err := ParseServerConfig(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Address != defaultListenAddress {
		t.Errorf("expected default address %q, got %q", defaultListenAddress, cfg.Address)
	}
	if cfg.Port != defaultListenPort {
		t.Errorf("expected default port %d, got %d", defaultListenPort, cfg.Port)
	}
}

func TestParseServerConfig_BothFields(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, "listen {\n  address = \"::1\"\n  port    = 9000\n}\n")
	cfg, err := ParseServerConfig(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Address != "::1" {
		t.Errorf("expected ::1, got %q", cfg.Address)
	}
	if cfg.Port != 9000 {
		t.Errorf("expected 9000, got %d", cfg.Port)
	}
}

func TestParseServerConfig_PortOnly(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, `listen { port = 7777 }`)
	cfg, err := ParseServerConfig(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Address != defaultListenAddress {
		t.Errorf("expected default address, got %q", cfg.Address)
	}
	if cfg.Port != 7777 {
		t.Errorf("expected 7777, got %d", cfg.Port)
	}
}

func TestParseServerConfig_NonLoopbackIPv4Accepted(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, `listen { address = "0.0.0.0" }`)
	cfg, err := ParseServerConfig(dir)
	if err != nil {
		t.Fatalf("unexpected error for valid non-loopback IPv4: %v", err)
	}
	if cfg.Address != "0.0.0.0" {
		t.Errorf("expected 0.0.0.0, got %q", cfg.Address)
	}
}

func TestParseServerConfig_NonLoopbackIPv6Accepted(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, "listen {\n  address = \"::\"\n}\n")
	cfg, err := ParseServerConfig(dir)
	if err != nil {
		t.Fatalf("unexpected error for valid non-loopback IPv6: %v", err)
	}
	if cfg.Address != "::" {
		t.Errorf("expected ::, got %q", cfg.Address)
	}
}

func TestParseServerConfig_InvalidAddress(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, `listen { address = "not-an-ip" }`)
	_, err := ParseServerConfig(dir)
	if err == nil {
		t.Fatal("expected error for non-IP address string")
	}
	if !strings.Contains(err.Error(), "not a valid IP address") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestParseServerConfig_PortOutOfRange_Zero(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, "listen {\n  address = \"127.0.0.1\"\n  port    = 0\n}\n")
	cfg, err := ParseServerConfig(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != defaultListenPort {
		t.Errorf("port=0 should fall back to default %d, got %d", defaultListenPort, cfg.Port)
	}
}

func TestParseServerConfig_PortOutOfRange_High(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, `listen { port = 99999 }`)
	_, err := ParseServerConfig(dir)
	if err == nil {
		t.Fatal("expected error for port 99999")
	}
	if !strings.Contains(err.Error(), "out of range") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestParseServerConfig_MalformedHCL(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, `listen { address = `)
	_, err := ParseServerConfig(dir)
	if err == nil {
		t.Fatal("expected parse error for malformed HCL")
	}
}

func TestResolveConfigDir_ExplicitArg(t *testing.T) {
	got, err := ResolveConfigDir("/tmp/custom-config")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "/tmp/custom-config" {
		t.Errorf("expected /tmp/custom-config, got %q", got)
	}
}

func TestResolveConfigDir_XDGConfigHome(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg-config")
	got, err := ResolveConfigDir("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join("/tmp/xdg-config", "job-assassin")
	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestResolveConfigDir_Default(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	got, err := ResolveConfigDir("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	home, _ := os.UserHomeDir()
	want := filepath.Join(home, ".config", "job-assassin")
	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestParseServerConfig_AIAbsent(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, "listen {\n  port = 9000\n}\n")
	cfg, err := ParseServerConfig(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.AIConfig != nil {
		t.Errorf("expected nil AIConfig when ai block absent")
	}
}

func TestParseServerConfig_AIValid(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, `
ai {
  base_url = "http://localhost:11434/v1"
  model    = "qwen2.5:14b"
}
`)
	cfg, err := ParseServerConfig(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.AIConfig == nil {
		t.Fatal("expected non-nil AIConfig")
	}
	if cfg.AIConfig.BaseURL != "http://localhost:11434/v1" {
		t.Errorf("unexpected base_url: %q", cfg.AIConfig.BaseURL)
	}
	if cfg.AIConfig.Model != "qwen2.5:14b" {
		t.Errorf("unexpected model: %q", cfg.AIConfig.Model)
	}
	if cfg.AIConfig.SupportsTools {
		t.Error("expected supports_tools to default to false")
	}
	if cfg.AIConfig.Timeout != defaultAITimeout {
		t.Errorf("expected default timeout, got %v", cfg.AIConfig.Timeout)
	}
}

func TestParseServerConfig_AIWithTimeout(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, `
ai {
  base_url = "http://localhost:11434/v1"
  model    = "qwen2.5:14b"
  timeout  = "60s"
}
`)
	cfg, err := ParseServerConfig(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.AIConfig.Timeout.Seconds() != 60 {
		t.Errorf("expected 60s timeout, got %v", cfg.AIConfig.Timeout)
	}
}

func TestParseServerConfig_AIWithSupportsTools(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, `
ai {
  base_url       = "http://localhost:11434/v1"
  model          = "qwen2.5:14b"
  supports_tools = true
}
`)
	cfg, err := ParseServerConfig(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.AIConfig.SupportsTools {
		t.Error("expected supports_tools = true")
	}
}

func TestParseServerConfig_AIMissingBaseURL(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, `
ai {
  model = "qwen2.5:14b"
}
`)
	_, err := ParseServerConfig(dir)
	if err == nil {
		t.Fatal("expected error for missing base_url")
	}
	if !strings.Contains(err.Error(), "base_url") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestParseServerConfig_AIInvalidBaseURL(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, `
ai {
  base_url = "not-a-url"
  model    = "qwen2.5:14b"
}
`)
	_, err := ParseServerConfig(dir)
	if err == nil {
		t.Fatal("expected error for invalid base_url")
	}
	if !strings.Contains(err.Error(), "not a valid URL") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestParseServerConfig_AIMissingModel(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, `
ai {
  base_url = "http://localhost:11434/v1"
}
`)
	_, err := ParseServerConfig(dir)
	if err == nil {
		t.Fatal("expected error for missing model")
	}
	if !strings.Contains(err.Error(), "model") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestParseServerConfig_AIWithPerAgentModels(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, `
ai {
  base_url = "http://localhost:11434/v1"
  model    = "qwen2.5:14b"

  hitman {
    model = "qwen2.5:32b"
  }

  ghostwriter {
    model = "qwen2.5:14b"
  }

  handler {
    model = "qwen2.5:7b"
  }
}
`)
	cfg, err := ParseServerConfig(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.AIConfig.HitmanModel != "qwen2.5:32b" {
		t.Errorf("expected HitmanModel qwen2.5:32b, got %q", cfg.AIConfig.HitmanModel)
	}
	if cfg.AIConfig.GhostwriterModel != "qwen2.5:14b" {
		t.Errorf("expected GhostwriterModel qwen2.5:14b, got %q", cfg.AIConfig.GhostwriterModel)
	}
	if cfg.AIConfig.HandlerModel != "qwen2.5:7b" {
		t.Errorf("expected HandlerModel qwen2.5:7b, got %q", cfg.AIConfig.HandlerModel)
	}
	if cfg.AIConfig.Model != "qwen2.5:14b" {
		t.Errorf("expected top-level model qwen2.5:14b, got %q", cfg.AIConfig.Model)
	}
}

func TestParseServerConfig_AIWithPerAgentModelFallback(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, `
ai {
  base_url = "http://localhost:11434/v1"
  model    = "qwen2.5:14b"

  hitman {
    model = "qwen2.5:32b"
  }
}
`)
	cfg, err := ParseServerConfig(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.AIConfig.HitmanModel != "qwen2.5:32b" {
		t.Errorf("expected HitmanModel qwen2.5:32b, got %q", cfg.AIConfig.HitmanModel)
	}
	if cfg.AIConfig.GhostwriterModel != "qwen2.5:14b" {
		t.Errorf("expected GhostwriterModel to fall back to top-level model, got %q", cfg.AIConfig.GhostwriterModel)
	}
	if cfg.AIConfig.HandlerModel != "qwen2.5:14b" {
		t.Errorf("expected HandlerModel to fall back to top-level model, got %q", cfg.AIConfig.HandlerModel)
	}
}

func TestParseServerConfig_AIInvalidTimeout(t *testing.T) {
	dir := t.TempDir()
	writeHCL(t, dir, `
ai {
  base_url = "http://localhost:11434/v1"
  model    = "qwen2.5:14b"
  timeout  = "not-a-duration"
}
`)
	_, err := ParseServerConfig(dir)
	if err == nil {
		t.Fatal("expected error for invalid timeout")
	}
	if !strings.Contains(err.Error(), "not a valid duration") {
		t.Errorf("unexpected error message: %v", err)
	}
}
