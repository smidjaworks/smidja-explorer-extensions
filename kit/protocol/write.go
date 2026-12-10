package protocol

import (
	"encoding/json"
	"net/http"
	"sync"
)

// WriteJSON writes v as a JSON reply with the given status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Stream writes an ndjson reply: progress lines, then the reply envelope.
// It is safe for use by several goroutines.
type Stream struct {
	mu sync.Mutex
	w  http.ResponseWriter
	f  http.Flusher
}

// NewStream starts an ndjson reply on w.
func NewStream(w http.ResponseWriter) *Stream {
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	f, _ := w.(http.Flusher)
	return &Stream{w: w, f: f}
}

// Line writes one JSON value as a line and flushes it.
func (s *Stream) Line(v any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = json.NewEncoder(s.w).Encode(v)
	if s.f != nil {
		s.f.Flush()
	}
}
