// Package config provides configuration management for Guidara
package config

import (
	"github.com/caarlos0/env/v11"
)

// Config holds the application configuration
type Config struct {
	Port              int    `env:"PORT" envDefault:"8010"`
	Host              string `env:"HOST" envDefault:"localhost"`
	ClaudeCodeCommand string `env:"CLAUDE_CODE_COMMAND" envDefault:"claude"`
	ClaudeCodePath    string `env:"CLAUDE_CODE_PATH" envDefault:""`
	BaseDirectory     string `env:"BASE_DIRECTORY" envDefault:"~/Project"`
	LogDirectory      string `env:"LOG_DIRECTORY" envDefault:"./logs"`
	SessionDirectory  string `env:"SESSION_DIRECTORY" envDefault:"./sessions"`
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	cfg := &Config{}

	if err := env.Parse(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
