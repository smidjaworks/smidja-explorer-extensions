package server_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	deadlinks "smidja.app/extensions/dead-links"
	"smidja.app/extensions/dead-links/internal/linkcheck"
	"smidja.app/extensions/dead-links/internal/protocol"
	"smidja.app/extensions/dead-links/internal/schematest"
	"smidja.app/extensions/dead-links/internal/server"
	"smidja.app/extensions/dead-links/internal/texts"
)

// The end-to-end test: the real server in-process behind its key, fake
// sites with the answers of smidja explorer's live check fixture
// (cmd/fakesites there), a folder's files sent in two batches as the app
// sends them, the ndjson read line by line and every line checked against
// the family schema.

const (
	e2eKey = "e2e-7c1d"
	e2eRun = "0b9e4f62-3a71-4c2d-9f08-5e6a7b8c9d10"
	// e2eTimeout is the checker's timeout per address; /slow/ answers
	// later.
	e2eTimeout = 300 * time.Millisecond
)

// fakeSites answers as fakesites does: /ok/ 200, /404/, /410/, /500/,
// /slow/ past the timeout, /redirect-404/ and /redirect-ok/, /head-refused/
// (HEAD 405, GET 200).
func fakeSites(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/ok/", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("/404/", http.NotFound)
	mux.HandleFunc("/410/", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusGone) })
	mux.HandleFunc("/500/", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) })
	mux.HandleFunc("/slow/", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(10 * e2eTimeout):
			w.WriteHeader(http.StatusOK)
		case <-r.Context().Done():
		}
	})
	mux.HandleFunc("/redirect-404/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/404/"+strings.TrimPrefix(r.URL.Path, "/redirect-404/"), http.StatusFound)
	})
	mux.HandleFunc("/redirect-ok/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/ok/"+strings.TrimPrefix(r.URL.Path, "/redirect-ok/"), http.StatusFound)
	})
	mux.HandleFunc("/head-refused/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func extension(t *testing.T) *httptest.Server {
	t.Helper()
	tx, err := texts.Load(deadlinks.Files)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := deadlinks.Files.ReadFile("extension.json")
	served, err := tx.Served(raw)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(server.New(server.Config{
		Key: e2eKey, Manifest: served, Texts: tx,
		Checker: linkcheck.New(linkcheck.Options{Timeout: e2eTimeout}),
	}))
	t.Cleanup(srv.Close)
	return srv
}

// e2eFile is one file of the folder: where its addresses are given, the
// kinds they point at, and whether it must be tagged.
type e2eFile struct {
	ref      int64
	posts    []string // the settled posts' kinds
	sidecars []string // the sidecars' post kinds
	held     bool
	tagged   bool
}

var e2eFolder = [][]e2eFile{
	{ // batch 1
		{ref: 1, posts: []string{"ok"}},
		{ref: 2, sidecars: []string{"404"}, tagged: true},
		{ref: 3, sidecars: []string{"ok", "410"}, tagged: true},
		{ref: 4, posts: []string{"500"}},
		{ref: 5},
		{ref: 6, sidecars: []string{"slow"}},
	},
	{ // batch 2
		{ref: 7, posts: []string{"redirect-404"}, tagged: true},
		{ref: 8, posts: []string{"redirect-ok"}, sidecars: []string{"head-refused"}},
		{ref: 9, held: true},
		{ref: 10, posts: []string{"head-refused"}, sidecars: []string{"404"}, tagged: true},
		{ref: 11, sidecars: []string{"500", "slow"}},
	},
}

// given is the file as the app gives it with file.facts and file.sources.
func (f e2eFile) given(site string) map[string]any {
	g := map[string]any{"ref": f.ref, "kind": "image"}
	if f.held {
		g["held"] = true
		return g
	}
	g["name"] = fmt.Sprintf("p%04d.png", f.ref)
	g["path"] = "fixture/" + g["name"].(string)
	var posts []map[string]any
	for i, k := range f.posts {
		posts = append(posts, map[string]any{"site": "fake", "url": fmt.Sprintf("%s/%s/p%04d-post%d", site, k, f.ref, i+1)})
	}
	if posts != nil {
		g["sources"] = map[string]any{"posts": posts}
	}
	var sidecars []map[string]any
	for i, k := range f.sidecars {
		name := []string{g["name"].(string) + ".json", fmt.Sprintf("p%04d.yaml", f.ref)}[i]
		sidecars = append(sidecars, map[string]any{"name": name, "postURL": fmt.Sprintf("%s/%s/p%04d-%d", site, k, f.ref, i+1)})
	}
	if sidecars != nil {
		g["sidecars"] = sidecars
	}
	return g
}

func command(site string, index int) map[string]any {
	files := []map[string]any{}
	for _, f := range e2eFolder[index-1] {
		files = append(files, f.given(site))
	}
	return map[string]any{
		"command": "check-links",
		"scope":   "folder",
		"folder":  map[string]any{"path": "fixture", "name": "fixture", "files": 11},
		"files":   files,
		"batch":   map[string]any{"run": e2eRun, "index": index, "count": len(e2eFolder)},
	}
}

// call sends one files.command and answers its lines, the envelope checked
// against the schema first.
func call(t *testing.T, schema *schematest.Schema, ext string, data map[string]any) [][]byte {
	t.Helper()
	env := map[string]any{
		"protocol": 1,
		"app":      map[string]any{"id": "explorer", "name": "smidja explorer", "version": "0.9.0", "profile": 1},
		"call":     map[string]any{"id": fmt.Sprintf("6f1c2a4e-8b0d-4c39-9e57-2d1f0a6b7c1%d", data["batch"].(map[string]any)["index"]), "hook": "files.command", "attempt": 1, "at": "2026-12-10T09:00:00Z"},
		"language": "en",
		"data":     data,
	}
	schema.Check(t, "request", env)
	body, _ := json.Marshal(env)
	req, _ := http.NewRequest(http.MethodPost, ext+"/hooks/files.command", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Smidja-Key", e2eKey)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	var lines [][]byte
	sc := bufio.NewScanner(res.Body)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		lines = append(lines, append([]byte(nil), sc.Bytes()...))
	}
	return lines
}

// answer checks the progress lines and the reply against the schema and
// answers the reply.
func answer(t *testing.T, schema *schematest.Schema, lines [][]byte, links int) protocol.CommandReply {
	t.Helper()
	if len(lines) < 2 {
		t.Fatalf("%d lines, want progress and the reply", len(lines))
	}
	var last protocol.Progress
	for _, line := range lines[:len(lines)-1] {
		schema.Check(t, "progressLine", line)
		var p protocol.ProgressLine
		_ = json.Unmarshal(line, &p)
		if p.Progress.Total != links || p.Progress.Done < last.Done {
			t.Errorf("progress %+v after %+v, want a total of %d", p.Progress, last, links)
		}
		last = p.Progress
	}
	if last.Done != links {
		t.Errorf("the last progress %+v, want %d done", last, links)
	}
	reply := lines[len(lines)-1]
	schema.Check(t, "reply", reply)
	var env struct {
		OK    json.RawMessage `json:"ok"`
		Error *protocol.Error `json:"error"`
	}
	if err := json.Unmarshal(reply, &env); err != nil || env.Error != nil {
		t.Fatalf("reply %s: %v", reply, err)
	}
	schema.Check(t, "filesCommandReply", []byte(env.OK))
	var ok protocol.CommandReply
	_ = json.Unmarshal(env.OK, &ok)
	return ok
}

func TestFolderInTwoBatches(t *testing.T) {
	schema := schematest.Load(t)
	site, ext := fakeSites(t), extension(t)
	var replies []protocol.CommandReply
	for i := range e2eFolder {
		lines := call(t, schema, ext.URL, command(site.URL, i+1))
		replies = append(replies, answer(t, schema, lines, linksOf(e2eFolder[i])))
	}
	for i, r := range replies {
		got, want := tagged(t, r), wantTagged(e2eFolder[i])
		if !slices.Equal(got, want) {
			t.Errorf("batch %d tagged %v, want %v", i+1, got, want)
		}
	}
	if replies[0].Toast != nil || replies[0].View != nil {
		t.Errorf("the first batch answered %+v, %+v; the toast comes with the last", replies[0].Toast, replies[0].View)
	}
	// 13 links; dead: 404, 410, redirect-404, 404 on four pictures; not
	// checked: 500, slow, 500, slow.
	want := "Links checked: 13. Dead: 4, on pictures: 4. Could not check: 4."
	if last := replies[len(replies)-1]; last.Toast == nil || last.Toast.Text != want {
		t.Errorf("the last toast %+v, want %q", last.Toast, want)
	}
}

func linksOf(files []e2eFile) int {
	n := 0
	for _, f := range files {
		n += len(f.posts) + len(f.sidecars)
	}
	return n
}

// tagged are the refs a reply tags, each with the dead link tag alone.
func tagged(t *testing.T, r protocol.CommandReply) []int64 {
	t.Helper()
	var refs []int64
	if r.Tags == nil {
		return refs
	}
	for _, pair := range r.Tags.Add {
		if !slices.Equal(pair.Names, []string{server.DeadTag}) {
			t.Errorf("tagged %v with %v", pair.Refs, pair.Names)
		}
		refs = append(refs, pair.Refs...)
	}
	slices.Sort(refs)
	return refs
}

func wantTagged(files []e2eFile) []int64 {
	var refs []int64
	for _, f := range files {
		if f.tagged {
			refs = append(refs, f.ref)
		}
	}
	return refs
}
