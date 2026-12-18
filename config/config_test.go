package config

import "testing"

func TestGetConfigDefaults(t *testing.T) {
	for _, k := range []string{"PORT", "HOST", "UPDATE_INTERVAL", "LOG_LEVEL", "DEFAULT_AUTH_TOKEN"} {
		t.Setenv(k, "")
	}

	cfg := GetConfig()
	if cfg.Port != "62571" {
		t.Errorf("Port = %q, want 62571", cfg.Port)
	}
	if cfg.Host != "0.0.0.0" {
		t.Errorf("Host = %q, want 0.0.0.0", cfg.Host)
	}
	if cfg.UpdateInterval != 1 {
		t.Errorf("UpdateInterval = %d, want 1", cfg.UpdateInterval)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("LogLevel = %q, want info", cfg.LogLevel)
	}
	if cfg.DefaultAuthToken != "pull-goat-default-token" {
		t.Errorf("DefaultAuthToken = %q", cfg.DefaultAuthToken)
	}
}

func TestGetConfigFromEnv(t *testing.T) {
	t.Setenv("PORT", "18080")
	t.Setenv("HOST", "0.0.0.0")
	t.Setenv("UPDATE_INTERVAL", "5")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("DEFAULT_AUTH_TOKEN", "custom")

	cfg := GetConfig()
	if cfg.Port != "18080" || cfg.Host != "0.0.0.0" || cfg.UpdateInterval != 5 ||
		cfg.LogLevel != "debug" || cfg.DefaultAuthToken != "custom" {
		t.Errorf("env values not applied: %+v", cfg)
	}
}

func TestGetConfigInvalidIntervalFallsBack(t *testing.T) {
	t.Setenv("UPDATE_INTERVAL", "not-a-number")
	if cfg := GetConfig(); cfg.UpdateInterval != 1 {
		t.Errorf("UpdateInterval = %d, want fallback 1", cfg.UpdateInterval)
	}
}
