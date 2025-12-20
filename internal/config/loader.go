package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func LoadConfig(path string) (*Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(file, &cfg); err != nil {
		return nil, err
	}

	if err := validate(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func validate(cfg *Config) error {
	if cfg.Schedule.StartHour < 0 || cfg.Schedule.EndHour > 24 {
		return fmt.Errorf("invalid business hours")
	}

	if cfg.Limits.MaxConnectionsPerDay <= 0 {
		return fmt.Errorf("max_connections_per_day must be > 0")
	}

	if cfg.Limits.CooldownSeconds < 30 {
		return fmt.Errorf("cooldown too aggressive")
	}

	return nil
}
