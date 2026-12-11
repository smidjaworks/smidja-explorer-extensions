package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCopyTemplate(t *testing.T) {
	src, dst := t.TempDir(), filepath.Join(t.TempDir(), "hello")
	write(t, filepath.Join(src, "go.mod"), "module smidja.app/extensions/go-docker-template\n")
	write(t, filepath.Join(src, "cmd", "go-docker-template", "main.go"), "// Command go-docker-template\npackage main\n")
	if err := copyTemplate(src, dst, "hello"); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		"go.mod":            "module smidja.app/extensions/hello",
		"cmd/hello/main.go": "// Command hello",
	} {
		raw, err := os.ReadFile(filepath.Join(dst, path))
		if err != nil || !strings.HasPrefix(string(raw), want) || strings.Contains(string(raw), templateID) {
			t.Errorf("%s: %q, %v; want it to start %q", path, raw, err, want)
		}
	}
}

func TestValidID(t *testing.T) {
	for id, want := range map[string]bool{"dead-links": true, "a": true, "Dead": false, "1x": false, "a_b": false} {
		if validID.MatchString(id) != want {
			t.Errorf("%q: %v", id, !want)
		}
	}
}

func TestImageTag(t *testing.T) {
	if got := imageTag("ghcr.io/smidjaworks/dead-links:0.1.0@sha256:00"); got != "ghcr.io/smidjaworks/dead-links:0.1.0" {
		t.Errorf("imageTag: %q", got)
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}
