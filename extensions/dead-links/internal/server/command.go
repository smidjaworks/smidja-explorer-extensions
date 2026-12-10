package server

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"smidja.app/extensions/dead-links/internal/linkcheck"
	"smidja.app/extensions/dead-links/internal/protocol"
)

// The commands; both check the given files' links.
var commands = map[string]bool{"check-links": true, "check-links-files": true}

func (s *server) command(w http.ResponseWriter, r *http.Request, req protocol.Request, lang string) {
	var data protocol.FilesCommand
	if err := json.Unmarshal(req.Data, &data); err != nil {
		s.fail(w, protocol.CodeInvalid, s.Texts.Get(lang, "error.invalid", "why", err))
		return
	}
	switch {
	case !commands[data.Command]:
		s.fail(w, protocol.CodeInvalid, s.Texts.Get(lang, "error.command", "command", data.Command))
		return
	case data.Files == nil:
		// A folder's files come from the app, in batches: a container
		// cannot run rl.
		s.fail(w, protocol.CodeInvalid, s.Texts.Get(lang, "error.nofiles"))
		return
	}
	l := collect(data.Files)
	stream := protocol.NewStream(w)
	results := s.check(r.Context(), stream, l.addresses, lang)
	batch := outcomeOf(l, results)
	total, last := s.runs.add(data.Batch, batch)
	stream.Line(protocol.OK(s.commandReply(batch, total, last, runOf(data.Batch), lang)))
}

func runOf(b *protocol.Batch) string {
	if b == nil {
		return ""
	}
	return b.Run
}

// check checks the addresses, streaming a progress line at the start, at
// most every ProgressEvery after, and at the end.
func (s *server) check(ctx context.Context, stream *protocol.Stream, addresses []string, lang string) []linkcheck.Result {
	ctx, cancel := context.WithTimeout(ctx, s.Deadline)
	defer cancel()
	p := &progress{stream: stream, total: len(addresses), every: s.ProgressEvery, text: func(done, total int) string {
		return s.Texts.Get(lang, "progress", "done", done, "total", total)
	}}
	p.report(0, true)
	results := s.Checker.CheckAll(ctx, addresses, func(n int) { p.report(n, n == len(addresses)) })
	return results
}

// progress writes progress lines, no closer together than every.
type progress struct {
	mu     sync.Mutex
	stream *protocol.Stream
	total  int
	every  time.Duration
	last   time.Time
	text   func(done, total int) string
}

func (p *progress) report(done int, force bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !force && time.Since(p.last) < p.every {
		return
	}
	p.last = time.Now()
	p.stream.Line(protocol.ProgressLine{Progress: protocol.Progress{Done: done, Total: p.total, Text: p.text(done, p.total)}})
}
