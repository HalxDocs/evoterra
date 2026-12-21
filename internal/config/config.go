// Package config holds runtime configuration from the environment.
// Defaults bind to loopback only (blueprint §10 security boundary).
package config

import "os"

// Config is the server configuration.
type Config struct {
	Addr   string
	DBPath string
	WebDir string
}

// FromEnv reads EVOTERRA_* variables with local-first defaults.
func FromEnv() Config {
	get := func(key, def string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		return def
	}
	return Config{
		Addr:   get("EVOTERRA_ADDR", "127.0.0.1:8080"),
		DBPath: get("EVOTERRA_DB_PATH", "data/evoterra.db"),
		WebDir: get("EVOTERRA_WEB_DIR", "web/dist"),
	}
}
