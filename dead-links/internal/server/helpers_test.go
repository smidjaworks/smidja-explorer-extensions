package server

import (
	"bufio"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	deadlinks "smidja.app/extensions/dead-links"
	"smidja.app/extensions/dead-links/internal/linkcheck"
	"smidja.app/extensions/dead-links/internal/protocol"
	"smidja.app/extensions/dead-links/internal/schematest"
	"smidja.app/extensions/dead-links/internal/texts"
)

const testKey = "k-3f9a1c"

// fixture is the extension's server and a site its links point at.
type fixture struct {
	t      *testing.T
	schema *schematest.Schema
	ext    *httptest.Server
	site   *httptest.Server
	hits   atomic.Int32
}

func newFixture(t *testing.T, dialog bool) *fixture {
	t.Helper()
	f := &fixture{t: t, schema: schematest.Load(t)}
	f.site = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.hits.Add(1)
		switch r.URL.Path {
		case "/gone":
			w.WriteHeader(http.StatusGone)
		case "/missing":
			http.NotFound(w, r)
		case "/down":
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	t.Cleanup(f.site.Close)
	tx, err := texts.Load(deadlinks.Files)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := deadlinks.Files.ReadFile("extension.json")
	served, err := tx.Served(raw)
	if err != nil {
		t.Fatal(err)
	}
	f.ext = httptest.NewServer(New(Config{
		Key: testKey, Manifest: served, Texts: tx, Dialog: dialog,
		Checker: linkcheck.New(linkcheck.Options{Timeout: 2 * time.Second}),
	}))
	t.Cleanup(f.ext.Close)
	return f
}

// file is a given file whose settled post is the site's path.
func (f *fixture) file(ref int64, paths ...string) protocol.GivenFile {
	g := protocol.GivenFile{Ref: ref, Kind: "image", Name: "pic-" + string(rune('a'+ref%26)) + ".png", Sources: &protocol.Sources{}}
	for _, p := range paths {
		g.Sources.Posts = append(g.Sources.Posts, protocol.Post{Site: "example", URL: f.site.URL + p})
	}
	return g
}

func envelope(hook, lang string, data any) map[string]any {
	return map[string]any{
		"protocol": 1,
		"app":      map[string]any{"id": "explorer", "name": "smidja explorer", "version": "0.9.0", "profile": 1},
		"call":     map[string]any{"id": "6f1c2a4e-8b0d-4c39-9e57-2d1f0a6b7c11", "hook": hook, "attempt": 1, "at": "2026-12-10T09:00:00Z"},
		"language": lang,
		"data":     data,
	}
}

// post sends a call, the envelope first checked against the schema, and
// answers the lines of the reply.
func (f *fixture) post(hook, lang string, data any) (int, [][]byte) {
	f.t.Helper()
	env := envelope(hook, lang, data)
	f.schema.Check(f.t, "request", env)
	body, _ := json.Marshal(env)
	req, _ := http.NewRequest(http.MethodPost, f.ext.URL+"/hooks/"+hook, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Smidja-Key", testKey)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		f.t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var lines [][]byte
	sc := bufio.NewScanner(res.Body)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		lines = append(lines, append([]byte(nil), sc.Bytes()...))
	}
	return res.StatusCode, lines
}

// reply checks the last line as a reply envelope and its ok as def, and
// decodes it into out.
func (f *fixture) reply(lines [][]byte, def string, out any) protocol.Reply {
	f.t.Helper()
	if len(lines) == 0 {
		f.t.Fatal("no reply")
	}
	last := lines[len(lines)-1]
	f.schema.Check(f.t, "reply", last)
	var env struct {
		protocol.Reply
		OK json.RawMessage `json:"ok"`
	}
	if err := json.Unmarshal(last, &env); err != nil {
		f.t.Fatal(err)
	}
	if env.OK != nil {
		f.schema.Check(f.t, def, []byte(env.OK))
		if out != nil {
			_ = json.Unmarshal(env.OK, out)
		}
	}
	return env.Reply
}
