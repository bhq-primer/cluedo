package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	AnthropicAPIKey string `yaml:"anthropic_api_key"`
	ProxyURL        string `yaml:"proxy_url"`
	InsecureTLS     bool   `yaml:"insecure_tls"`
}

func Load() (*Config, error) {
	// Try to find config.yaml in the current directory or next to the executable
	paths := []string{
		"config.yaml",
	}

	execPath, err := os.Executable()
	if err == nil {
		paths = append(paths, filepath.Join(filepath.Dir(execPath), "config.yaml"))
	}

	var data []byte
	for _, p := range paths {
		data, err = os.ReadFile(p)
		if err == nil {
			break
		}
	}

	if data == nil {
		return nil, fmt.Errorf("config.yaml not found")
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config.yaml: %w", err)
	}

	return &cfg, nil
}
