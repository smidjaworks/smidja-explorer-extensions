package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testIndex is an index of one extension, with a word to escape.
const testIndex = `{"items": [{"name": "smidja.ready", "publisher": {"name": "smidja"}, "versions": [
	{"version": "0.2.0", "key": "ed25519:abc", "iconUrl": "/base/v1/icons/a.svg",
	 "title": {"en": "Ready <one>"}, "about": {"en": "What it does"}, "attributes": {"run": {"runtime": "docker"}}},
	{"version": "0.1.0", "title": {"en": "Old"}}]}]}`

// TestLanding writes the page from the index: the newest version, escaped.
func TestLanding(t *testing.T) {
	r := repo{root: t.TempDir()}
	site := filepath.Join(r.root, "dist", "site")
	if err := r.writeLanding(site); err == nil {
		t.Error("a page without a source")
	}
	write(t, filepath.Join(r.root, "docs", "images", "logo.svg"), "<svg/>")
	write(t, filepath.Join(site, "v1", "products", product, "kinds", "extension", "index.json"), testIndex)
	if err := r.writeLanding(site); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(site, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Ready &lt;one&gt;", "What it does", "0.2.0", "ed25519:abc", `src="/base/v1/icons/a.svg"`, repoURL + "/tree/main/extensions/ready", "Runs in Docker", `href="` + appURL + `"`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	if strings.Contains(string(raw), "Old") {
		t.Error("the page shows an older version")
	}
	for _, name := range []string{"landing.css", "logo.svg", "Geist-Variable.woff2", "Geist-OFL.txt"} {
		if _, err := os.Stat(filepath.Join(site, "assets", name)); err != nil {
			t.Error(err)
		}
	}
}
