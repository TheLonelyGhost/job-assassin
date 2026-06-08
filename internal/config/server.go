package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/hashicorp/hcl/v2/hclsimple"
)

const (
	defaultListenAddress = "127.0.0.1"
	defaultListenPort    = 8983
	defaultAITimeout     = 120 * time.Second
)

type hclServerFile struct {
	Listen *hclListenBlock `hcl:"listen,block"`
	AI     *hclAIBlock     `hcl:"ai,block"`
}

type hclListenBlock struct {
	Address string `hcl:"address,optional"`
	Port    int    `hcl:"port,optional"`
}

type hclAIBlock struct {
	BaseURL       string              `hcl:"base_url"`
	Model         string              `hcl:"model"`
	SupportsTools bool                `hcl:"supports_tools,optional"`
	Timeout       string              `hcl:"timeout,optional"`
	Hitman        *hclAgentModelBlock `hcl:"hitman,block"`
	Ghostwriter   *hclAgentModelBlock `hcl:"ghostwriter,block"`
	Handler       *hclAgentModelBlock `hcl:"handler,block"`
}

type hclAgentModelBlock struct {
	Model string `hcl:"model,optional"`
}

// AIConfig holds settings for the LLM API client.
type AIConfig struct {
	BaseURL          string
	Model            string
	SupportsTools    bool
	Timeout          time.Duration
	HitmanModel      string
	GhostwriterModel string
	HandlerModel     string
}

// ServerConfig holds the parsed server listen and AI configuration.
type ServerConfig struct {
	Address  string
	Port     int
	AIConfig *AIConfig
}

// ResolveConfigDir resolves the configuration directory path.
func ResolveConfigDir(configDir string) (string, error) {
	if configDir != "" {
		return configDir, nil
	}

	xdgConfigHome := os.Getenv("XDG_CONFIG_HOME")
	if xdgConfigHome != "" {
		return filepath.Join(xdgConfigHome, "job-assassin"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "job-assassin"), nil
}

// ParseServerConfig reads and parses the server.hcl configuration file.
func ParseServerConfig(configDir string) (*ServerConfig, error) {
	cfg := &ServerConfig{
		Address: defaultListenAddress,
		Port:    defaultListenPort,
	}

	path := filepath.Join(configDir, "server.hcl")
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}

	var file hclServerFile
	if err := hclsimple.DecodeFile(path, nil, &file); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}

	if file.Listen != nil {
		if file.Listen.Address != "" {
			cfg.Address = file.Listen.Address
		}
		if file.Listen.Port != 0 {
			cfg.Port = file.Listen.Port
		}
	}

	if net.ParseIP(cfg.Address) == nil {
		return nil, fmt.Errorf("listen.address %q is not a valid IP address", cfg.Address)
	}

	if cfg.Port < 1 || cfg.Port > 65535 {
		return nil, fmt.Errorf("listen.port %d is out of range; must be 1–65535", cfg.Port)
	}

	if file.AI != nil {
		if file.AI.BaseURL == "" {
			return nil, fmt.Errorf("ai.base_url is required when ai block is present")
		}
		if u, err := url.ParseRequestURI(file.AI.BaseURL); err != nil || u.Scheme == "" || u.Host == "" {
			return nil, fmt.Errorf("ai.base_url %q is not a valid URL", file.AI.BaseURL)
		}
		if file.AI.Model == "" {
			return nil, fmt.Errorf("ai.model is required when ai block is present")
		}

		aiTimeout := defaultAITimeout
		if file.AI.Timeout != "" {
			d, err := time.ParseDuration(file.AI.Timeout)
			if err != nil {
				return nil, fmt.Errorf("ai.timeout %q is not a valid duration: %w", file.AI.Timeout, err)
			}
			aiTimeout = d
		}

		hitmanModel := file.AI.Model
		if file.AI.Hitman != nil && file.AI.Hitman.Model != "" {
			hitmanModel = file.AI.Hitman.Model
		}
		ghostwriterModel := file.AI.Model
		if file.AI.Ghostwriter != nil && file.AI.Ghostwriter.Model != "" {
			ghostwriterModel = file.AI.Ghostwriter.Model
		}
		handlerModel := file.AI.Model
		if file.AI.Handler != nil && file.AI.Handler.Model != "" {
			handlerModel = file.AI.Handler.Model
		}

		cfg.AIConfig = &AIConfig{
			BaseURL:          file.AI.BaseURL,
			Model:            file.AI.Model,
			SupportsTools:    file.AI.SupportsTools,
			Timeout:          aiTimeout,
			HitmanModel:      hitmanModel,
			GhostwriterModel: ghostwriterModel,
			HandlerModel:     handlerModel,
		}
	}

	return cfg, nil
}
