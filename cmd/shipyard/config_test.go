package main

import (
	"log/slog"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name      string
		env       map[string]string
		wantErr   bool
		wantAddr  string
		wantLevel slog.Level
	}{
		{name: "missing secret", env: map[string]string{}, wantErr: true},
		{name: "defaults", env: map[string]string{"SHIPYARD_WEBHOOK_SECRET": "x"}, wantAddr: ":8080", wantLevel: slog.LevelInfo},
		{name: "overrides", env: map[string]string{"SHIPYARD_WEBHOOK_SECRET": "x", "SHIPYARD_ADDR": ":9090", "SHIPYARD_LOG_LEVEL": "debug"}, wantAddr: ":9090", wantLevel: slog.LevelDebug},
		{name: "invalid level", env: map[string]string{"SHIPYARD_WEBHOOK_SECRET": "x", "SHIPYARD_LOG_LEVEL": "loud"}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := loadConfig(func(k string) string { return tc.env[k] })
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr {
				return
			}
			if cfg.addr != tc.wantAddr || cfg.logLevel != tc.wantLevel {
				t.Fatalf("got addr=%q level=%v, want addr=%q level=%v", cfg.addr, cfg.logLevel, tc.wantAddr, tc.wantLevel)
			}
		})
	}
}
