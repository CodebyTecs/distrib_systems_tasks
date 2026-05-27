package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	cfg := Load()
	if cfg.HTTPPort == "" || cfg.DBURL == "" || cfg.JWTSecret == "" || cfg.ConferenceMockMode == "" {
		t.Fatalf("expected defaults")
	}
}
