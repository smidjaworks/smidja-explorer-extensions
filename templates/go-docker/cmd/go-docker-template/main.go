// Command go-docker-template is the template's extension: an HTTP server
// on SMIDJA_PORT (default 8080), on SMIDJA_HOST (default 127.0.0.1; its
// image sets 0.0.0.0 inside the container), that answers only calls carrying SMIDJA_KEY.
package main

import (
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	extension "smidja.app/extensions/go-docker-template"
	"smidja.app/extensions/go-docker-template/internal/hook"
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
	key, err := serve.Key()
	if err != nil {
		return err
	}
	t, manifest, err := serve.Load(extension.Files)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              net.JoinHostPort(serve.Env("SMIDJA_HOST", "127.0.0.1"), serve.Env("SMIDJA_PORT", "8080")),
		Handler:           serve.Handler(serve.Config{Key: key, Manifest: manifest, Texts: t, Log: log, Hooks: hook.Hooks(t, log)}),
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      11 * time.Minute,
	}
	return serve.Run(log, srv)
}
