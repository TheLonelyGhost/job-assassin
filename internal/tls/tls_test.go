package tls

import (
	"bytes"
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func newNopLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

type captureHandler struct {
	records []slog.Record
}

func (h *captureHandler) Enabled(_ context.Context, _ slog.Level) bool { return true }
func (h *captureHandler) Handle(_ context.Context, r slog.Record) error {
	h.records = append(h.records, r)
	return nil
}
func (h *captureHandler) WithAttrs(_ []slog.Attr) slog.Handler { return h }
func (h *captureHandler) WithGroup(_ string) slog.Handler      { return h }

func newCapture() (*slog.Logger, *captureHandler) {
	h := &captureHandler{}
	return slog.New(h), h
}

func parseCertsFromFile(t *testing.T, path string) []*x509.Certificate {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var certs []*x509.Certificate
	for {
		var block *pem.Block
		block, data = pem.Decode(data)
		if block == nil {
			break
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			t.Fatalf("parse cert in %s: %v", path, err)
		}
		certs = append(certs, cert)
	}
	return certs
}

func parseKeyFromFile(t *testing.T, path string) *rsa.PrivateKey {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	block, _ := pem.Decode(data)
	if block == nil {
		t.Fatalf("no PEM block in %s", path)
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		t.Fatalf("parse key in %s: %v", path, err)
	}
	return key
}

func fileMode(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	return info.Mode().Perm()
}

func TestEnsureTLS_BothAbsent_GeneratesAllFiles(t *testing.T) {
	dir := t.TempDir()
	logger, _ := newCapture()

	if err := EnsureTLS(dir, logger); err != nil {
		t.Fatalf("EnsureTLS: %v", err)
	}

	tlsDir := filepath.Join(dir, "tls")
	for _, name := range []string{"root.pem", "root.crt", "server.pem", "server.crt", "server.bundle.crt"} {
		if !fileExists(filepath.Join(tlsDir, name)) {
			t.Errorf("expected %s to exist", name)
		}
	}

	if got := fileMode(t, filepath.Join(tlsDir, "root.pem")); got != 0o600 {
		t.Errorf("root.pem: want 0600, got %04o", got)
	}
	if got := fileMode(t, filepath.Join(tlsDir, "server.pem")); got != 0o600 {
		t.Errorf("server.pem: want 0600, got %04o", got)
	}
	for _, name := range []string{"root.crt", "server.crt", "server.bundle.crt"} {
		if got := fileMode(t, filepath.Join(tlsDir, name)); got != 0o600 {
			t.Errorf("%s: want 0600, got %04o", name, got)
		}
	}
}

func TestEnsureTLS_BundleAbsent_GenerationRuns(t *testing.T) {
	dir := t.TempDir()
	tlsDir := filepath.Join(dir, "tls")
	if err := os.MkdirAll(tlsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tlsDir, "server.pem"), []byte("placeholder"), 0o600); err != nil {
		t.Fatal(err)
	}

	logger, _ := newCapture()
	if err := EnsureTLS(dir, logger); err != nil {
		t.Fatalf("EnsureTLS: %v", err)
	}

	if !fileExists(filepath.Join(tlsDir, "server.bundle.crt")) {
		t.Error("expected server.bundle.crt to be generated")
	}
}

func TestEnsureTLS_ServerKeyAbsent_GenerationRuns(t *testing.T) {
	dir := t.TempDir()
	tlsDir := filepath.Join(dir, "tls")
	if err := os.MkdirAll(tlsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tlsDir, "server.bundle.crt"), []byte("placeholder"), 0o644); err != nil {
		t.Fatal(err)
	}

	logger, _ := newCapture()
	if err := EnsureTLS(dir, logger); err != nil {
		t.Fatalf("EnsureTLS: %v", err)
	}

	if !fileExists(filepath.Join(tlsDir, "server.pem")) {
		t.Error("expected server.pem to be (re)generated")
	}
}

func TestEnsureTLS_BothPresent_SkipsGeneration(t *testing.T) {
	dir := t.TempDir()

	logger, capture := newCapture()
	if err := EnsureTLS(dir, logger); err != nil {
		t.Fatalf("first EnsureTLS: %v", err)
	}
	initialWarnCount := len(capture.records)

	logger2, capture2 := newCapture()
	if err := EnsureTLS(dir, logger2); err != nil {
		t.Fatalf("second EnsureTLS: %v", err)
	}
	if len(capture2.records) != 0 {
		t.Errorf("expected no warnings on second call, got %d", len(capture2.records))
	}
	_ = initialWarnCount
}

func TestEnsureTLS_RootCA_Properties(t *testing.T) {
	dir := t.TempDir()
	if err := EnsureTLS(dir, newNopLogger()); err != nil {
		t.Fatalf("EnsureTLS: %v", err)
	}

	tlsDir := filepath.Join(dir, "tls")

	key := parseKeyFromFile(t, filepath.Join(tlsDir, "root.pem"))
	if key.N.BitLen() != rsaBits {
		t.Errorf("root key: want %d bits, got %d", rsaBits, key.N.BitLen())
	}

	certs := parseCertsFromFile(t, filepath.Join(tlsDir, "root.crt"))
	if len(certs) != 1 {
		t.Fatalf("root.crt: want 1 cert, got %d", len(certs))
	}
	root := certs[0]

	if !root.IsCA {
		t.Error("root cert: IsCA should be true")
	}
	if root.Subject.String() != root.Issuer.String() {
		t.Error("root cert: should be self-signed (subject == issuer)")
	}

	wantDuration := rootCAValidity
	got := root.NotAfter.Sub(root.NotBefore)
	if diff := got - wantDuration; diff < -time.Minute || diff > time.Minute {
		t.Errorf("root cert validity: want ~%v, got %v", wantDuration, got)
	}
}

func TestEnsureTLS_ServerCert_Properties(t *testing.T) {
	dir := t.TempDir()
	if err := EnsureTLS(dir, newNopLogger()); err != nil {
		t.Fatalf("EnsureTLS: %v", err)
	}

	tlsDir := filepath.Join(dir, "tls")

	key := parseKeyFromFile(t, filepath.Join(tlsDir, "server.pem"))
	if key.N.BitLen() != rsaBits {
		t.Errorf("server key: want %d bits, got %d", rsaBits, key.N.BitLen())
	}

	rootCerts := parseCertsFromFile(t, filepath.Join(tlsDir, "root.crt"))
	serverCerts := parseCertsFromFile(t, filepath.Join(tlsDir, "server.crt"))
	if len(serverCerts) != 1 {
		t.Fatalf("server.crt: want 1 cert, got %d", len(serverCerts))
	}
	server := serverCerts[0]

	if server.IsCA {
		t.Error("server cert: IsCA should be false")
	}

	pool := x509.NewCertPool()
	pool.AddCert(rootCerts[0])
	if _, err := server.Verify(x509.VerifyOptions{Roots: pool}); err != nil {
		t.Errorf("server cert does not verify against root CA: %v", err)
	}

	wantDuration := serverCertValidity
	got := server.NotAfter.Sub(server.NotBefore)
	if diff := got - wantDuration; diff < -time.Minute || diff > time.Minute {
		t.Errorf("server cert validity: want ~%v, got %v", wantDuration, got)
	}
}

func TestEnsureTLS_ServerCert_SANs(t *testing.T) {
	dir := t.TempDir()
	if err := EnsureTLS(dir, newNopLogger()); err != nil {
		t.Fatalf("EnsureTLS: %v", err)
	}

	certs := parseCertsFromFile(t, filepath.Join(dir, "tls", "server.crt"))
	server := certs[0]

	wantIPs := []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}
	for _, want := range wantIPs {
		found := false
		for _, ip := range server.IPAddresses {
			if ip.Equal(want) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("server cert missing IP SAN %s", want)
		}
	}

	wantDNS := []string{"localhost", "*.localhost"}
	for _, want := range wantDNS {
		found := false
		for _, dns := range server.DNSNames {
			if dns == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("server cert missing DNS SAN %q", want)
		}
	}
}

func TestEnsureTLS_Bundle_TwoCertsLeafFirst(t *testing.T) {
	dir := t.TempDir()
	if err := EnsureTLS(dir, newNopLogger()); err != nil {
		t.Fatalf("EnsureTLS: %v", err)
	}

	certs := parseCertsFromFile(t, filepath.Join(dir, "tls", "server.bundle.crt"))
	if len(certs) != 2 {
		t.Fatalf("bundle: want 2 certs, got %d", len(certs))
	}

	leaf := certs[0]
	ca := certs[1]

	if leaf.IsCA {
		t.Error("bundle: first cert should be leaf, not CA")
	}
	if !ca.IsCA {
		t.Error("bundle: second cert should be CA")
	}

	serverCertData, err := os.ReadFile(filepath.Join(dir, "tls", "server.crt"))
	if err != nil {
		t.Fatal(err)
	}
	bundleData, err := os.ReadFile(filepath.Join(dir, "tls", "server.bundle.crt"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(bundleData, serverCertData) {
		t.Error("bundle: does not start with server.crt content")
	}
}

func TestEnsureTLS_WarnOnGenerate_NotOnSkip(t *testing.T) {
	dir := t.TempDir()

	logger1, capture1 := newCapture()
	if err := EnsureTLS(dir, logger1); err != nil {
		t.Fatalf("EnsureTLS: %v", err)
	}
	warnCount := 0
	for _, r := range capture1.records {
		if r.Level == slog.LevelWarn {
			warnCount++
		}
	}
	if warnCount != 1 {
		t.Errorf("expected exactly 1 WARN on generation, got %d", warnCount)
	}

	logger2, capture2 := newCapture()
	if err := EnsureTLS(dir, logger2); err != nil {
		t.Fatalf("second EnsureTLS: %v", err)
	}
	for _, r := range capture2.records {
		if r.Level == slog.LevelWarn {
			t.Errorf("expected no WARN when skipping, got: %s", r.Message)
		}
	}
}

func TestEnsureTLS_UnwritableDir_ReturnsError(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("skipping: running as root, permission checks don't apply")
	}
	parent := t.TempDir()
	if err := os.Chmod(parent, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o755) })

	configDir := filepath.Join(parent, "config")
	if err := EnsureTLS(configDir, newNopLogger()); err == nil {
		t.Error("expected error when tls/ dir cannot be created, got nil")
	}
}

func TestEnsureTLS_RootPemBlockedByDir_ReturnsError(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("skipping: running as root, permission checks don't apply")
	}
	dir := t.TempDir()
	tlsDir := filepath.Join(dir, "tls")
	if err := os.MkdirAll(filepath.Join(tlsDir, "root.pem"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := EnsureTLS(dir, newNopLogger()); err == nil {
		t.Error("expected error when root.pem is a directory, got nil")
	}
}

func TestEnsureTLS_RootCrtBlockedByDir_ReturnsError(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("skipping: running as root, permission checks don't apply")
	}
	dir := t.TempDir()
	tlsDir := filepath.Join(dir, "tls")
	if err := os.MkdirAll(filepath.Join(tlsDir, "root.crt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := EnsureTLS(dir, newNopLogger()); err == nil {
		t.Error("expected error when root.crt is a directory, got nil")
	}
}

func TestEnsureTLS_ServerPemBlockedByDir_ReturnsError(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("skipping: running as root, permission checks don't apply")
	}
	dir := t.TempDir()
	tlsDir := filepath.Join(dir, "tls")
	if err := os.MkdirAll(filepath.Join(tlsDir, "server.pem"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := EnsureTLS(dir, newNopLogger()); err == nil {
		t.Error("expected error when server.pem is a directory, got nil")
	}
}

func TestEnsureTLS_ServerCrtBlockedByDir_ReturnsError(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("skipping: running as root, permission checks don't apply")
	}
	dir := t.TempDir()
	tlsDir := filepath.Join(dir, "tls")
	if err := os.MkdirAll(filepath.Join(tlsDir, "server.crt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := EnsureTLS(dir, newNopLogger()); err == nil {
		t.Error("expected error when server.crt is a directory, got nil")
	}
}

func TestEnsureTLS_BundleBlockedByDir_ReturnsError(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("skipping: running as root, permission checks don't apply")
	}
	dir := t.TempDir()
	tlsDir := filepath.Join(dir, "tls")
	if err := os.MkdirAll(filepath.Join(tlsDir, "server.bundle.crt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := EnsureTLS(dir, newNopLogger()); err == nil {
		t.Error("expected error when server.bundle.crt is a directory, got nil")
	}
}
