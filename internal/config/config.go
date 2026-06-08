package config

import (
	"os"
	"path/filepath"
)

// Config holds runtime configuration for the application.
type Config struct {
	DataDir string
}

// Resolve determines the data directory from a flag value or XDG defaults.
func Resolve(dataDir string) (*Config, error) {
	if dataDir != "" {
		return &Config{DataDir: dataDir}, nil
	}

	xdgDataHome := os.Getenv("XDG_DATA_HOME")
	if xdgDataHome != "" {
		return &Config{DataDir: filepath.Join(xdgDataHome, "job-assassin")}, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return &Config{DataDir: filepath.Join(home, ".local", "share", "job-assassin")}, nil
}
