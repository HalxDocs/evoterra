// Package config holds runtime configuration from the environment.
// Defaults bind to loopback only (blueprint §10 security boundary).
package config

import (
	"os"
	"strconv"
)

// Config is the server configuration.
type Config struct {
	Addr   string
	DBPath string
	WebDir string
	// DebugSeed, when set (EVOTERRA_DEBUG_SEED), makes runs created without
	// an explicit seed deterministic in development (blueprint §9).
	DebugSeed *int64
}

// FromEnv reads EVOTERRA_* variables with local-first defaults. Unparseable
// optional values are ignored rather than crashing a dev server.
func FromEnv() Config {
	get := func(key, def string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		return def
	}
	cfg := Config{
		Addr:   get("EVOTERRA_ADDR", "127.0.0.1:8080"),
		DBPath: get("EVOTERRA_DB_PATH", "data/evoterra.db"),
		WebDir: get("EVOTERRA_WEB_DIR", "web/dist"),
	}
	if v := os.Getenv("EVOTERRA_DEBUG_SEED"); v != "" {
		if seed, err := strconv.ParseInt(v, 10, 64); err == nil {
			cfg.DebugSeed = &seed
		}
	}
	return cfg
}
