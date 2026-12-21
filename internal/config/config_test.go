package config

import "testing"

func TestFromEnvDefaults(t *testing.T) {
	t.Setenv("EVOTERRA_ADDR", "")
	t.Setenv("EVOTERRA_DB_PATH", "")
	t.Setenv("EVOTERRA_WEB_DIR", "")
	cfg := FromEnv()
	if cfg.Addr != "127.0.0.1:8080" {
		t.Fatalf("default addr must bind loopback, got %q", cfg.Addr)
	}
	if cfg.DBPath != "data/evoterra.db" || cfg.WebDir != "web/dist" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestFromEnvOverrides(t *testing.T) {
	t.Setenv("EVOTERRA_ADDR", "127.0.0.1:9999")
	t.Setenv("EVOTERRA_DB_PATH", "/tmp/x.db")
	t.Setenv("EVOTERRA_WEB_DIR", "/tmp/web")
	cfg := FromEnv()
	if cfg.Addr != "127.0.0.1:9999" || cfg.DBPath != "/tmp/x.db" || cfg.WebDir != "/tmp/web" {
		t.Fatalf("overrides not applied: %+v", cfg)
	}
}

func TestFromEnvDebugSeed(t *testing.T) {
	t.Setenv("EVOTERRA_DEBUG_SEED", "481029")
	cfg := FromEnv()
	if cfg.DebugSeed == nil || *cfg.DebugSeed != 481029 {
		t.Fatalf("debug seed not parsed: %+v", cfg.DebugSeed)
	}
	t.Setenv("EVOTERRA_DEBUG_SEED", "not-a-number")
	if cfg := FromEnv(); cfg.DebugSeed != nil {
		t.Fatalf("invalid debug seed must be ignored, got %v", *cfg.DebugSeed)
	}
	t.Setenv("EVOTERRA_DEBUG_SEED", "")
	if cfg := FromEnv(); cfg.DebugSeed != nil {
		t.Fatal("unset debug seed must be nil")
	}
}
