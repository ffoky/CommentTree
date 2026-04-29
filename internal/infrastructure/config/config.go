package config

import (
	"errors"
	"fmt"

	cleanenvport "github.com/wb-go/wbf/config/cleanenv-port"
)

type Config struct {
	HTTP     HTTPConfig     `yaml:"http"`
	Database DatabaseConfig `yaml:"database"`
}

type HTTPConfig struct {
	Addr    string `yaml:"addr"     env:"HTTP_ADDR" env-default:":8080"`
	GinMode string `yaml:"gin_mode" env:"GIN_MODE"  env-default:"debug"`
}

type DatabaseConfig struct {
	URL string `yaml:"url" env:"DATABASE_URL"`
}

func Load() (*Config, error) {
	var cfg Config
	if err := cleanenvport.Load(&cfg); err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	if cfg.Database.URL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}
	return &cfg, nil
}
