// Command dead-links is the dead link checker, an extension of smidja
// explorer: an HTTP server on SMIDJA_PORT (default 8080) that answers only
// calls carrying SMIDJA_KEY. DEAD_LINKS_DIALOG=1 answers Check links with
// the dialog of the dead links instead of the tags and a toast.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	deadlinks "smidja.app/extensions/dead-links"
	"smidja.app/extensions/dead-links/internal/linkcheck"
	"smidja.app/extensions/dead-links/internal/server"
	"smidja.app/extensions/dead-links/internal/texts"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config(log)
	if err != nil {
		return err
	}
	port := envOr("SMIDJA_PORT", "8080")
	srv := &http.Server{
		Addr:              net.JoinHostPort(envOr("DEAD_LINKS_HOST", "0.0.0.0"), port),
		Handler:           server.New(cfg),
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      11 * time.Minute,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shut)
	}()
	log.Info("listening", "addr", srv.Addr, "dialog", cfg.Dialog)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func config(log *slog.Logger) (server.Config, error) {
	key := os.Getenv("SMIDJA_KEY")
	if key == "" {
		return server.Config{}, errors.New("SMIDJA_KEY is not set; the app gives it when it starts the tool")
	}
	t, err := texts.Load(deadlinks.Files)
	if err != nil {
		return server.Config{}, err
	}
	raw, err := deadlinks.Files.ReadFile("extension.json")
	if err != nil {
		return server.Config{}, err
	}
	served, err := t.Served(raw)
	if err != nil {
		return server.Config{}, fmt.Errorf("the manifest: %w", err)
	}
	return server.Config{
		Key:           key,
		Manifest:      served,
		Texts:         t,
		Checker:       linkcheck.New(linkcheck.Options{UserAgent: "smidja-dead-links/0.1.0"}),
		Log:           log,
		Dialog:        os.Getenv("DEAD_LINKS_DIALOG") == "1",
		ProgressEvery: 250 * time.Millisecond,
	}, nil
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
