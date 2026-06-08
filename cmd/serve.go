package cmd

import (
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/thelonelyghost/job-assassin/internal/config"
	"github.com/thelonelyghost/job-assassin/internal/handler"
	"github.com/thelonelyghost/job-assassin/internal/store"
	internaltls "github.com/thelonelyghost/job-assassin/internal/tls"
)

// Execute is the entry point for the serve command.
func Execute() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	var dataDir string
	flag.StringVar(&dataDir, "data-dir", "", "data directory (default: $XDG_DATA_HOME/job-assassin)")
	flag.Parse()

	if err := run(dataDir, logger); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

func run(dataDir string, logger *slog.Logger) error {
	cfg, err := config.Resolve(dataDir)
	if err != nil {
		return fmt.Errorf("error resolving config: %w", err)
	}

	if err := os.MkdirAll(cfg.DataDir, 0o750); err != nil {
		return fmt.Errorf("error creating data directory: %w", err)
	}
	appsDir := cfg.DataDir + "/applications"
	if err := os.MkdirAll(appsDir, 0o750); err != nil {
		return fmt.Errorf("error creating applications directory: %w", err)
	}

	cfgDir, err := config.ResolveConfigDir("")
	if err != nil {
		return fmt.Errorf("error resolving config directory: %w", err)
	}
	serverCfg, err := config.ParseServerConfig(cfgDir)
	if err != nil {
		return fmt.Errorf("error reading server config: %w", err)
	}

	if err := internaltls.EnsureTLS(cfgDir, logger); err != nil {
		return fmt.Errorf("error ensuring TLS credentials: %w", err)
	}

	s := store.NewFlatFileStore(cfg.DataDir)
	mux := handler.NewRouter(s, serverCfg.AIConfig)

	addr := net.JoinHostPort(serverCfg.Address, fmt.Sprintf("%d", serverCfg.Port))
	certFile := filepath.Join(cfgDir, "tls", "server.bundle.crt")
	keyFile := filepath.Join(cfgDir, "tls", "server.pem")
	fmt.Fprintf(os.Stderr, "listening on https://%s\n", addr)
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	if err := srv.ListenAndServeTLS(certFile, keyFile); err != nil {
		return fmt.Errorf("server error: %w", err)
	}
	return nil
}
