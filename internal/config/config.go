// Package config provides configuration management for Guidara
package config

import (
	"os"
	"strconv"
)

// Config holds the application configuration
type Config struct {
	Port int    `env:"PORT" envDefault:"8080"`
	Host string `env:"HOST" envDefault:"localhost"`
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	cfg := &Config{
		Port: 8080,
		Host: "localhost",
	}

	// 環境変数からの設定読み込み
	if host := os.Getenv("HOST"); host != "" {
		cfg.Host = host
	}

	if portStr := os.Getenv("PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil {
			cfg.Port = port
		}
	}

	return cfg, nil
}
