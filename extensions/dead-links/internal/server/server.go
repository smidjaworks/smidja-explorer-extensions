// Package server is the extension's HTTP side: GET /extension (the
// manifest as served), POST /hooks/files.command (check the given files'
// links, streaming progress) and POST /hooks/action (the dialog's buttons),
// each refused without the app's key; the key, the manifest and the
// envelope are the kit's (kit/serve).
//
// server.go is the hooks and the settings; command.go files.command;
// links.go the addresses of the given files; runs.go a folder run's totals
// across its batches; reply.go the replies (tags and a toast, or the
// dialog); action.go the dialog's actions.
package server

import (
	"log/slog"
	"net/http"
	"time"

	"smidja.app/extensions/dead-links/internal/linkcheck"
	"smidja.app/extensions/kit/serve"
	"smidja.app/extensions/kit/texts"
)

// DeadTag is the tag the dead links' pictures get.
const DeadTag = "dead link"

// Config is what the server needs.
type Config struct {
	Key      string // SMIDJA_KEY; every request must carry it
	Manifest []byte // the served manifest
	Texts    *texts.Texts
	Checker  *linkcheck.Checker
	Log      *slog.Logger
	// Dialog answers Check links with the dialog of the dead links (M1b);
	// false answers with the tags and a toast (M1).
	Dialog bool
	// ProgressEvery is the least time between two progress lines.
	ProgressEvery time.Duration
	// Deadline is the most a files.command call checks for, under the
	// app's 10 minutes; what is left is counted as not checked.
	Deadline time.Duration
}

type server struct {
	Config
	runs *runs
}

// New makes the handler.
func New(cfg Config) http.Handler {
	if cfg.Log == nil {
		cfg.Log = slog.New(slog.DiscardHandler)
	}
	if cfg.Deadline <= 0 {
		cfg.Deadline = 9 * time.Minute
	}
	s := &server{Config: cfg, runs: newRuns()}
	return serve.Handler(serve.Config{
		Key: cfg.Key, Manifest: cfg.Manifest, Texts: cfg.Texts, Log: cfg.Log,
		Hooks: map[string]serve.Hook{"files.command": s.command, "action": s.action},
	})
}

func (s *server) fail(w http.ResponseWriter, code, message string) {
	serve.Fail(w, s.Log, code, message)
}
