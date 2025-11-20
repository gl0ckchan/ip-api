package config

import (
	"fmt"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Environment string        `env:"ENV" env-default:"dev"`
	Port        int           `env:"PORT" env-default:"8080"`
	Timeout     time.Duration `env:"HTTP_TIMEOUT" env-default:"30s"`

	RedisAddress  string `env:"REDIS_ADDRESS" env-default:"localhost:6379"`
	RedisPassword string `env:"REDIS_PASSWORD"`
}

func New() (*Config, error) {
	cfgPath := os.Getenv("CONFIG_PATH")
	cfg := &Config{}

	if cfgPath != "" {
		if err := cleanenv.ReadConfig(cfgPath, cfg); err != nil {
			return nil, fmt.Errorf("failed to parse config file: %w", err)
		}
		return cfg, nil
	}

	if err := cleanenv.ReadEnv(cfg); err != nil {
		return nil, fmt.Errorf("failed to parse env config: %w", err)
	}

	return cfg, nil
}
