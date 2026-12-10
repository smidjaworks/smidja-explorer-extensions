// Package serve is the HTTP side every extension here has (the family's
// protocol, docs/core/protocol.md in smidja-extensions): the caller's key
// checked on every request, GET /extension answering the served manifest,
// POST /hooks/{hook} decoded and sent to the extension's hook, and errors
// in the protocol's shape; and the program around it.
//
// handler.go is the handler; run.go the program's settings from its
// environment, its words and manifest, and serving until it is stopped.
//
// The words of its errors are the extension's: every locales/en.json has
// error.key, error.invalid ({why}) and error.hook ({hook}).
package serve

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"time"

	"smidja.app/extensions/kit/protocol"
	"smidja.app/extensions/kit/texts"
)

// MaxBody is the protocol's limit of a request body.
const MaxBody = 16 << 20

// Hook answers one hook point's call: req is its envelope, already
// checked, and lang the language to answer in.
type Hook func(w http.ResponseWriter, r *http.Request, req protocol.Request, lang string)

// Config is what the handler needs.
type Config struct {
	Key      string // SMIDJA_KEY; every request must carry it
	Manifest []byte // the served manifest
	Texts    *texts.Texts
	Log      *slog.Logger
	// Hooks are the hook points served, by name; any other is answered
	// unsupported.
	Hooks map[string]Hook
}

type handler struct{ Config }

// Handler makes the extension's handler.
func Handler(cfg Config) http.Handler {
	if cfg.Log == nil {
		cfg.Log = slog.New(slog.DiscardHandler)
	}
	h := &handler{Config: cfg}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /extension", h.manifest)
	mux.HandleFunc("POST /hooks/{hook}", h.hook)
	return h.withKey(mux)
}

func (h *handler) withKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("X-Smidja-Key")
		if h.Key == "" || subtle.ConstantTimeCompare([]byte(got), []byte(h.Key)) != 1 {
			h.Log.Warn("refused: wrong or missing key", "path", r.URL.Path)
			protocol.WriteJSON(w, http.StatusUnauthorized,
				protocol.Fail(protocol.CodeInvalid, h.Texts.Get(texts.Fallback, "error.key")))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *handler) manifest(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(h.Manifest)
}

func (h *handler) hook(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	name := r.PathValue("hook")
	req, err := protocol.Decode(http.MaxBytesReader(w, r.Body, MaxBody))
	lang := Language(req.Language)
	h.Log.Info("call", "hook", name, "call", req.Call.ID, "attempt", req.Call.Attempt)
	defer func() {
		h.Log.Info("call done", "hook", name, "call", req.Call.ID, "ms", time.Since(start).Milliseconds())
	}()
	hook, served := h.Hooks[name]
	switch {
	case err != nil:
		Fail(w, h.Log, protocol.CodeInvalid, h.Texts.Get(lang, "error.invalid", "why", err))
	case served:
		hook(w, r, req, lang)
	default:
		Fail(w, h.Log, protocol.CodeUnsupported, h.Texts.Get(lang, "error.hook", "hook", name))
	}
}

// Fail answers an error in the protocol's shape: HTTP 200, the code and
// the message, and logs it.
func Fail(w http.ResponseWriter, log *slog.Logger, code, message string) {
	log.Warn("call failed", "code", code, "message", message)
	protocol.WriteJSON(w, http.StatusOK, protocol.Fail(code, message))
}

// Language is the language to answer a call in: the request's, else the
// fallback.
func Language(l string) string {
	if l == "" {
		return texts.Fallback
	}
	return l
}
