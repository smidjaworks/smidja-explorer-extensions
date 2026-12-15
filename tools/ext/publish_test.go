package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fakeTools stands for smidja, mkt and marketplace: it records each call and does what the
// real one leaves behind, so publish's steps run without a key of the
// owner's, the other repositories or the network.
type fakeTools struct {
	t     *testing.T
	pub   string
	calls []string
	index string   // the index marketplace static writes
	ran   []string // the checks the configuration given to marketplace static lists
}

func (f *fakeTools) run(_, name string, args ...string) error {
	f.calls = append(f.calls, name+" "+args[0])
	switch {
	case name == "smidja" && args[1] == "check":
		return nil
	case name == "smidja":
		return os.WriteFile(flagValue(args, "--out"), []byte("package"), 0o644)
	case args[0] == "static":
		return f.static(args)
	case args[0] == "catalog":
		return f.catalog(args)
	}
	return fmt.Errorf("unexpected %s %v", name, args)
}

// static checks what publish gives marketplace static and writes a site.
func (f *fakeTools) static(args []string) error {
	var config struct {
		Publishers []struct{ Keys []string }
		Checks     []releaseChecks
	}
	raw, _ := os.ReadFile(flagValue(args, "-config"))
	if err := json.Unmarshal(raw, &config); err != nil || !slices.Equal(config.Publishers[0].Keys, []string{f.pub}) {
		f.t.Errorf("the configuration's publisher: %s, %v", raw, err)
	}
	if len(config.Checks) != 1 || config.Checks[0].Name != "smidja.ready" || config.Checks[0].Version != "0.1.0" || config.Checks[0].Kind != "extension" {
		f.t.Errorf("the configuration's checks: %s", raw)
	} else {
		f.ran = config.Checks[0].Ran
	}
	var key struct{ Public, Seed string }
	raw, _ = os.ReadFile(flagValue(args, "-key"))
	if err := json.Unmarshal(raw, &key); err != nil || key.Public != f.pub || key.Seed == "" {
		f.t.Errorf("the source key as mkt reads it: %v", err)
	}
	if flagValue(args, "-base") != defaultBase {
		f.t.Errorf("-base %q", flagValue(args, "-base"))
	}
	catalog := filepath.Join(flagValue(args, "-out"), "v1", "products", product, "catalog.json")
	if err := os.MkdirAll(filepath.Dir(catalog), 0o755); err != nil {
		return err
	}
	write(f.t, filepath.Join(filepath.Dir(catalog), "kinds", "extension", "index.json"), f.index)
	return os.WriteFile(catalog, []byte(`{"format":1}`), 0o644)
}

// catalog reads the catalogue as mkt catalog does, from the server publish
// started.
func (f *fakeTools) catalog(args []string) error {
	if flagValue(args, "-key") != f.pub || !slices.Contains(args, "-static") {
		f.t.Errorf("catalog %v", args)
	}
	res, err := http.Get(flagValue(args, "-server") + "/v1/products/" + product + "/catalog.json")
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK || string(body) != `{"format":1}` {
		return fmt.Errorf("the served catalogue: %s %q", res.Status, body)
	}
	return nil
}

func flagValue(args []string, name string) string {
	if i := slices.Index(args, name); i >= 0 && i+1 < len(args) {
		return args[i+1]
	}
	return ""
}

// fixture is a repository with two extensions, one whose image is not
// pushed, the market files, and a key outside it.
func fixture(t *testing.T) (publishing, *fakeTools) {
	t.Helper()
	root := t.TempDir()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	pubText := base64.StdEncoding.EncodeToString(pub)
	manifest := `{"id": %q, "version": "0.1.0", "publisher": {"id": "smidja"}, "run": {"runtime": "docker", "image": "ghcr.io/smidjaworks/%s:0.1.0@sha256:%s"}}`
	write(t, filepath.Join(root, "extensions", "ready", "extension.json"), fmt.Sprintf(manifest, "ready", "ready", strings.Repeat("a", 64)))
	write(t, filepath.Join(root, "extensions", "draft", "extension.json"), fmt.Sprintf(manifest, "draft", "draft", strings.Repeat("0", 64)))
	write(t, filepath.Join(root, "market", "static.json"), `{"products": [], "publishers": [{"id": "smidja", "name": "smidja", "keys": []}]}`)
	write(t, filepath.Join(root, "market", "publisher.pub"), "# the publisher's key\n"+pubText+"\n")
	write(t, filepath.Join(root, "docs", "images", "logo.svg"), "<svg/>")
	key := filepath.Join(t.TempDir(), "smidja.key")
	write(t, key, base64.StdEncoding.EncodeToString(priv.Seed())+"\n")
	f := &fakeTools{t: t, pub: pubText, index: testIndex}
	write(t, filepath.Join(root, "extensions", "ready", "go.mod"), "module smidja.app/extensions/ready\n")
	live := func(string, extension) error { f.calls = append(f.calls, "live"); return nil }
	return publishing{r: repo{root: root}, run: f.run, smidja: tool{argv: []string{"smidja"}},
		mkt: tool{argv: []string{"mkt"}}, market: tool{argv: []string{"marketplace"}}, key: key, base: defaultBase, liveFn: live}, f
}

func TestPublish(t *testing.T) {
	p, f := fixture(t)
	if err := p.publish(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"smidja extension", "smidja extension", "marketplace static", "mkt catalog"}; !slices.Equal(f.calls, want) {
		t.Errorf("calls %q, want %q", f.calls, want)
	}
	if want := []string{checkProduct}; !slices.Equal(f.ran, want) {
		t.Errorf("checks %q, want %q", f.ran, want)
	}
	if _, err := os.Stat(filepath.Join(p.r.root, "dist", "packages", "ready-0.1.0.smidja-extension")); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(filepath.Join(p.r.root, "dist", "site", "index.html")); err != nil {
		t.Error(err)
	}
}

// TestPublishNotListed fails when the source leaves a release out, as
// marketplace static does for an image it cannot reach, and leaves nothing
// for pages to commit.
func TestPublishNotListed(t *testing.T) {
	p, f := fixture(t)
	f.index = `{"items": []}`
	if err := p.publish(); err == nil || !strings.Contains(err.Error(), "smidja.ready 0.1.0") {
		t.Errorf("published a source without its extension: %v", err)
	}
	if _, err := os.Stat(filepath.Join(p.r.root, "dist", "site")); err == nil {
		t.Error("the failed source is still in dist/site")
	}
}

func TestCheckListed(t *testing.T) {
	site := t.TempDir()
	write(t, indexFile(site), `{"items": [{"name": "smidja.a", "versions": [{"version": "0.2.0"}]}], "revoked": {"versions": [{"name": "smidja.b", "version": "0.1.0"}]}}`)
	listed := []releaseChecks{{Name: "smidja.a", Version: "0.2.0"}, {Name: "smidja.b", Version: "0.1.0"}}
	if err := checkListed(site, listed); err != nil {
		t.Errorf("a listed and a revoked release: %v", err)
	}
	if err := checkListed(site, []releaseChecks{{Name: "smidja.a", Version: "0.3.0"}}); err == nil {
		t.Error("a release that is not listed passed")
	}
}

// TestPublishLive runs the conformance check too and lists it.
func TestPublishLive(t *testing.T) {
	p, f := fixture(t)
	p.live = true
	if err := p.publish(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"smidja extension", "live", "smidja extension", "marketplace static", "mkt catalog"}; !slices.Equal(f.calls, want) {
		t.Errorf("calls %q, want %q", f.calls, want)
	}
	if want := []string{checkProduct, checkConformance}; !slices.Equal(f.ran, want) {
		t.Errorf("checks %q, want %q", f.ran, want)
	}
}

// TestPublishCheckFails stops before packing when a check fails.
func TestPublishCheckFails(t *testing.T) {
	p, f := fixture(t)
	p.live = true
	p.liveFn = func(string, extension) error { return errFailed }
	if err := p.publish(); err == nil || slices.Contains(f.calls, "marketplace static") {
		t.Errorf("published: %v, calls %q", err, f.calls)
	}
}

func TestPublishRefuses(t *testing.T) {
	for name, spoil := range map[string]func(p *publishing){
		"no key":          func(p *publishing) { p.key = "" },
		"placeholder pub": func(p *publishing) { write(t, p.pubFile(), "# none yet\n") },
		"another key": func(p *publishing) {
			other, _, _ := ed25519.GenerateKey(rand.Reader)
			write(t, p.pubFile(), base64.StdEncoding.EncodeToString(other)+"\n")
		},
		"a full URL": func(p *publishing) { p.base = "https://example.com/x" },
	} {
		t.Run(name, func(t *testing.T) {
			p, f := fixture(t)
			spoil(&p)
			if err := p.publish(); err == nil || len(f.calls) > 0 {
				t.Errorf("published: %v, calls %q", err, f.calls)
			}
		})
	}
}

func (p publishing) pubFile() string { return filepath.Join(p.r.root, "market", "publisher.pub") }

func TestCheckSizes(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "v1", "small"), "12345")
	if err := checkSizes(dir, 5); err != nil {
		t.Error(err)
	}
	write(t, filepath.Join(dir, "v1", "large"), "123456")
	if err := checkSizes(dir, 5); err == nil || !strings.Contains(err.Error(), "large") {
		t.Errorf("a file over the cap: %v", err)
	}
}

func TestRemoveInDist(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{root, filepath.Join(root, "dist"), filepath.Join(root, "market"), filepath.Join(root, "dist", "..", "x")} {
		if err := removeInDist(root, dir); err == nil {
			t.Errorf("%s removed", dir)
		}
	}
}
