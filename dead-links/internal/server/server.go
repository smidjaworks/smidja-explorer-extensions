// Package server is the extension's HTTP side: GET /extension (the
// manifest as served), POST /hooks/files.command (check the given files'
// links, streaming progress) and POST /hooks/action (the dialog's buttons),
// each refused without the app's key.
//
// server.go is the routes, the key and the envelope; command.go
// files.command; links.go the addresses of the given files; runs.go a
// folder run's totals across its batches; reply.go the replies (tags and a
// toast, or the dialog); action.go the dialog's actions.
package server

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"time"

	"smidja.app/extensions/dead-links/internal/linkcheck"
	"smidja.app/extensions/dead-links/internal/protocol"
	"smidja.app/extensions/dead-links/internal/texts"
)

// maxBody is the protocol's limit of a request body.
const maxBody = 16 << 20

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
	mux := http.NewServeMux()
	mux.HandleFunc("GET /extension", s.manifest)
	mux.HandleFunc("POST /hooks/{hook}", s.hook)
	return s.withKey(mux)
}

func (s *server) withKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("X-Smidja-Key")
		if s.Key == "" || subtle.ConstantTimeCompare([]byte(got), []byte(s.Key)) != 1 {
			s.Log.Warn("refused: wrong or missing key", "path", r.URL.Path)
			protocol.WriteJSON(w, http.StatusUnauthorized,
				protocol.Fail(protocol.CodeInvalid, s.Texts.Get(texts.Fallback, "error.key")))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) manifest(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(s.Manifest)
}

func (s *server) hook(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	hook := r.PathValue("hook")
	req, err := protocol.Decode(http.MaxBytesReader(w, r.Body, maxBody))
	lang := language(req.Language)
	s.Log.Info("call", "hook", hook, "call", req.Call.ID, "attempt", req.Call.Attempt)
	defer func() {
		s.Log.Info("call done", "hook", hook, "call", req.Call.ID, "ms", time.Since(start).Milliseconds())
	}()
	switch {
	case err != nil:
		s.fail(w, protocol.CodeInvalid, s.Texts.Get(lang, "error.invalid", "why", err))
	case hook == "files.command":
		s.command(w, r, req, lang)
	case hook == "action":
		s.action(w, req, lang)
	default:
		s.fail(w, protocol.CodeUnsupported, s.Texts.Get(lang, "error.hook", "hook", hook))
	}
}

func (s *server) fail(w http.ResponseWriter, code, message string) {
	s.Log.Warn("call failed", "code", code, "message", message)
	protocol.WriteJSON(w, http.StatusOK, protocol.Fail(code, message))
}

func language(l string) string {
	if l == "" {
		return texts.Fallback
	}
	return l
}
