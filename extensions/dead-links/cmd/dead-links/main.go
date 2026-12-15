// Command dead-links is the dead link checker, an extension of smidja
// explorer: an HTTP server on SMIDJA_PORT (default 8080) that answers only
// calls carrying SMIDJA_KEY. DEAD_LINKS_DIALOG=1 answers Check links with
// the dialog of the dead links instead of the tags and a toast, and
// DEAD_LINKS_CONTAINER=1, which its image sets, says it runs in a
// container, where localhost is not the owner's computer. It listens
// on DEAD_LINKS_HOST, else SMIDJA_HOST, else 127.0.0.1: only this
// computer. Its image sets SMIDJA_HOST=0.0.0.0, as inside the container
// Docker publishes the port only on the host's 127.0.0.1.
package main

import (
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	deadlinks "smidja.app/extensions/dead-links"
	"smidja.app/extensions/dead-links/internal/linkcheck"
	"smidja.app/extensions/dead-links/internal/server"
	"smidja.app/extensions/kit/serve"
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
	host := serve.Env("DEAD_LINKS_HOST", serve.Env("SMIDJA_HOST", "127.0.0.1"))
	srv := &http.Server{
		Addr:              net.JoinHostPort(host, serve.Env("SMIDJA_PORT", "8080")),
		Handler:           server.New(cfg),
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      11 * time.Minute,
	}
	return serve.Run(log, srv, "dialog", cfg.Dialog)
}

func config(log *slog.Logger) (server.Config, error) {
	key, err := serve.Key()
	if err != nil {
		return server.Config{}, err
	}
	t, served, err := serve.Load(deadlinks.Files)
	if err != nil {
		return server.Config{}, err
	}
	return server.Config{
		Key:      key,
		Manifest: served,
		Texts:    t,
		Checker: linkcheck.New(linkcheck.Options{
			UserAgent: "smidja-dead-links/0.1.1",
			Container: os.Getenv("DEAD_LINKS_CONTAINER") == "1",
		}),
		Log:           log,
		Dialog:        os.Getenv("DEAD_LINKS_DIALOG") == "1",
		ProgressEvery: 250 * time.Millisecond,
	}, nil
}
