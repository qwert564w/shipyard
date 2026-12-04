package main

import (
	"errors"
	"fmt"
	"log/slog"
)

type config struct {
	addr          string
	webhookSecret []byte
	logLevel      slog.Level
}

func loadConfig(getenv func(string) string) (config, error) {
	secret := getenv("SHIPYARD_WEBHOOK_SECRET")
	if secret == "" {
		return config{}, errors.New("SHIPYARD_WEBHOOK_SECRET is required")
	}

	cfg := config{addr: ":8080", webhookSecret: []byte(secret), logLevel: slog.LevelInfo}
	if v := getenv("SHIPYARD_ADDR"); v != "" {
		cfg.addr = v
	}
	if v := getenv("SHIPYARD_LOG_LEVEL"); v != "" {
		if err := cfg.logLevel.UnmarshalText([]byte(v)); err != nil {
			return config{}, fmt.Errorf("parse SHIPYARD_LOG_LEVEL: %w", err)
		}
	}
	return cfg, nil
}
