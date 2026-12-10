package server

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	deadlinks "smidja.app/extensions/dead-links"
	"smidja.app/extensions/dead-links/internal/linkcheck"
	"smidja.app/extensions/kit/exttest"
	"smidja.app/extensions/kit/protocol"
	"smidja.app/extensions/kit/texts"
)

const testKey = "k-3f9a1c"

// fixture is the extension's server and a site its links point at.
type fixture struct {
	t      *testing.T
	schema *exttest.Schema
	ext    *httptest.Server
	site   *httptest.Server
	hits   atomic.Int32
}

func newFixture(t *testing.T, dialog bool) *fixture {
	t.Helper()
	f := &fixture{t: t, schema: exttest.Load(t)}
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

// post sends a call, the envelope first checked against the schema, and
// answers the lines of the reply.
func (f *fixture) post(hook, lang string, data any) (int, [][]byte) {
	f.t.Helper()
	return f.schema.Call(f.t, f.ext.URL, testKey, hook, lang, data)
}

// reply checks the last line as a reply envelope and its ok as def, and
// decodes it into out.
func (f *fixture) reply(lines [][]byte, def string, out any) protocol.Reply {
	f.t.Helper()
	return f.schema.Reply(f.t, lines, def, out)
}
