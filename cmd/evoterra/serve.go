package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/HalxDocs/evoterra/internal/api"
	"github.com/HalxDocs/evoterra/internal/app"
	"github.com/HalxDocs/evoterra/internal/config"
	"github.com/HalxDocs/evoterra/internal/storage"
)

// cmdServe starts the local-first server: API + (built) web UI on loopback.
func cmdServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", "", "listen address (default from EVOTERRA_ADDR or 127.0.0.1:8080)")
	dbPath := fs.String("db", "", "SQLite path (default from EVOTERRA_DB_PATH or data/evoterra.db)")
	webDir := fs.String("web", "", "built web directory (default from EVOTERRA_WEB_DIR or web/dist)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg := config.FromEnv()
	if *addr != "" {
		cfg.Addr = *addr
	}
	if *dbPath != "" {
		cfg.DBPath = *dbPath
	}
	if *webDir != "" {
		cfg.WebDir = *webDir
	}
	store, err := storage.Open(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("open storage: %w", err)
	}
	defer store.Close()
	svc := app.NewService(store)
	if err := svc.LoadPersisted(); err != nil {
		return fmt.Errorf("load persisted runs: %w", err)
	}
	handler := api.New(svc, cfg.WebDir, api.WithDebugSeed(cfg.DebugSeed))
	srv := &http.Server{Addr: cfg.Addr, Handler: handler}
	log.Printf("evoterra listening on http://%s (db=%s web=%s)", cfg.Addr, cfg.DBPath, cfg.WebDir)
	if _, err := os.Stat(cfg.WebDir); err != nil {
		log.Printf("note: web build not found at %s — API only. Run: make web-build", cfg.WebDir)
	}
	return srv.ListenAndServe()
}
