// Package protocol holds the smidja extension protocol's shapes the
// extensions here use: the request envelope, the reply envelope and its
// errors, progress lines, the explorer profile's given file, the requests
// and replies of files.command and action, and the core blocks a view is
// made of. A shape gains a field when an extension needs it.
//
// protocol.go is the envelope and errors; profile.go the explorer
// profile's requests and replies; write.go writing them to HTTP.
package protocol

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Version is the core protocol version served.
const Version = 1

// The error codes of the protocol (core protocol §3).
const (
	CodeInvalid     = "invalid"
	CodeNotFound    = "not_found"
	CodeUnavailable = "unavailable"
	CodeUnsupported = "unsupported"
	CodeInternal    = "internal"
)

// Request is the envelope every POST carries.
type Request struct {
	Protocol int             `json:"protocol"`
	App      App             `json:"app"`
	Call     Call            `json:"call"`
	Language string          `json:"language"`
	Data     json.RawMessage `json:"data"`
}

// App names the calling app and the profile version its payload follows.
type App struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Profile int    `json:"profile"`
}

// Call identifies one call; its ID stays the same on a retry.
type Call struct {
	ID      string `json:"id"`
	Hook    string `json:"hook"`
	Attempt int    `json:"attempt"`
	At      string `json:"at"`
}

// Reply is the envelope of every answer: OK or Error, never both.
type Reply struct {
	Protocol int    `json:"protocol"`
	OK       any    `json:"ok,omitempty"`
	Error    *Error `json:"error,omitempty"`
}

// Error is a reply's error.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ProgressLine is one ndjson line of a long call's progress.
type ProgressLine struct {
	Progress Progress `json:"progress"`
}

// Progress says how far a call is.
type Progress struct {
	Done  int    `json:"done"`
	Total int    `json:"total"`
	Text  string `json:"text,omitempty"`
}

// OK wraps a hook point's reply in the envelope.
func OK(v any) Reply { return Reply{Protocol: Version, OK: v} }

// Fail wraps an error in the envelope.
func Fail(code, message string) Reply {
	return Reply{Protocol: Version, Error: &Error{Code: code, Message: Clip(message, 500)}}
}

// Decode reads an envelope and checks the fields every call needs.
func Decode(r io.Reader) (Request, error) {
	var req Request
	if err := json.NewDecoder(r).Decode(&req); err != nil {
		return req, fmt.Errorf("the body is not the envelope: %w", err)
	}
	switch {
	case req.Protocol != Version:
		return req, fmt.Errorf("protocol %d is not served", req.Protocol)
	case req.App.ID != "explorer":
		return req, errors.New("the app is not explorer")
	case len(req.Data) == 0:
		return req, errors.New("data is missing")
	}
	return req, nil
}

// Clip cuts s to at most n characters.
func Clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
