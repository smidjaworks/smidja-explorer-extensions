package serve

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"smidja.app/extensions/kit/texts"
)

// Key is SMIDJA_KEY, the key the app gives a tool it starts; an error when
// it is not set.
func Key() (string, error) {
	key := os.Getenv("SMIDJA_KEY")
	if key == "" {
		return "", errors.New("SMIDJA_KEY is not set; the app gives it when it starts the tool")
	}
	return key, nil
}

// Load reads the extension's words and its manifest from files, which hold
// extension.json and locales/*.json, and answers the words and the
// manifest as GET /extension serves it.
func Load(files fs.FS) (*texts.Texts, []byte, error) {
	t, err := texts.Load(files)
	if err != nil {
		return nil, nil, err
	}
	raw, err := fs.ReadFile(files, "extension.json")
	if err != nil {
		return nil, nil, err
	}
	served, err := t.Served(raw)
	if err != nil {
		return nil, nil, fmt.Errorf("the manifest: %w", err)
	}
	return t, served, nil
}

// Env is the variable name's value, or fallback when it is empty.
func Env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

// Run serves srv until an interrupt or SIGTERM, then gives the calls under
// way five seconds to end. attrs go on the "listening" line of the log.
func Run(log *slog.Logger, srv *http.Server, attrs ...any) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return runUntil(ctx, log, srv, attrs...)
}

// runUntil is Run, stopped when ctx ends.
func runUntil(ctx context.Context, log *slog.Logger, srv *http.Server, attrs ...any) error {
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shut)
	}()
	log.Info("listening", append([]any{"addr", srv.Addr}, attrs...)...)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	<-ended // ListenAndServe returns when Shutdown starts, not when it is done
	return nil
}
