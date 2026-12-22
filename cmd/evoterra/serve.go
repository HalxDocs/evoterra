package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/HalxDocs/evoterra/internal/api"
	"github.com/HalxDocs/evoterra/internal/app"
	"github.com/HalxDocs/evoterra/internal/config"
	"github.com/HalxDocs/evoterra/internal/storage"
)

// newServer builds the local HTTP server with defensive timeouts.
// WriteTimeout is deliberately 0: the SSE snapshot stream is long-lived.
// base is the parent of every request context, so cancelling it ends
// long-lived streams and makes graceful shutdown actually graceful.
func newServer(addr string, handler http.Handler, base context.Context) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       120 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return base },
	}
}

// cmdServe starts the local-first server and stops it on Ctrl-C / SIGTERM.
func cmdServe(args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return serve(ctx, args)
}

// serve runs the server until ctx is cancelled (graceful shutdown) or the
// listener fails. Split from cmdServe so tests can cancel it directly.
func serve(ctx context.Context, args []string) error {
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
	// Request contexts derive from baseCtx; cancelling it on shutdown ends
	// SSE streams instead of blocking until the shutdown deadline.
	baseCtx, cancelBase := context.WithCancel(context.Background())
	defer cancelBase()
	srv := newServer(cfg.Addr, handler, baseCtx)
	log.Printf("evoterra listening on http://%s (db=%s web=%s)", cfg.Addr, cfg.DBPath, cfg.WebDir)
	if _, err := os.Stat(cfg.WebDir); err != nil {
		log.Printf("note: web build not found at %s — API only. Run: make web-build", cfg.WebDir)
	}

	// Graceful shutdown: stop accepting, finish in-flight requests.
	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		log.Printf("shutting down…")
		cancelBase() // close long-lived streams (SSE) first
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			// A stuck client must not block exit or turn Ctrl-C into an error.
			log.Printf("forced close after shutdown timeout: %v", err)
			_ = srv.Close()
		}
		return nil
	}
}
