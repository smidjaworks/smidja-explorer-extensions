package server

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	deadlinks "smidja.app/extensions/dead-links"
	"smidja.app/extensions/dead-links/internal/protocol"
)

func TestManifestFilesAreValid(t *testing.T) {
	f := newFixture(t, false)
	raw, _ := deadlinks.Files.ReadFile("extension.json")
	f.schema.Check(t, "manifest", raw)
	for _, lang := range []string{"en", "cs"} {
		words, _ := deadlinks.Files.ReadFile("locales/" + lang + ".json")
		f.schema.Check(t, "locales", words)
	}
}

func TestServedManifest(t *testing.T) {
	f := newFixture(t, false)
	res := get(t, f.ext.URL+"/extension", testKey)
	defer func() { _ = res.Body.Close() }()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	f.schema.Check(t, "manifest", body)
	var served, file struct {
		ID          string         `json:"id"`
		App         string         `json:"app"`
		Permissions []string       `json:"permissions"`
		Run         any            `json:"run"`
		Name        map[string]any `json:"-"`
	}
	raw, _ := deadlinks.Files.ReadFile("extension.json")
	_ = json.Unmarshal(raw, &file)
	_ = json.Unmarshal(body, &served)
	if served.ID != file.ID || served.App != file.App || served.Run != nil {
		t.Errorf("served id %q app %q run %v; the file's id %q app %q, and no run", served.ID, served.App, served.Run, file.ID, file.App)
	}
	for _, p := range served.Permissions {
		if !slices.Contains(file.Permissions, p) {
			t.Errorf("served permission %q the file does not ask for", p)
		}
	}
	if strings.Contains(string(body), "%") {
		t.Errorf("a text key left unresolved: %s", body)
	}
}

func TestKeyRefused(t *testing.T) {
	f := newFixture(t, false)
	for _, key := range []string{"", "wrong"} {
		res := get(t, f.ext.URL+"/extension", key)
		body, _ := io.ReadAll(res.Body)
		_ = res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("key %q: status %d, want 401", key, res.StatusCode)
		}
		f.schema.Check(t, "reply", body)
		req, _ := http.NewRequest(http.MethodPost, f.ext.URL+"/hooks/files.command", strings.NewReader("{}"))
		req.Header.Set("X-Smidja-Key", key)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("key %q on a hook: status %d, want 401", key, res.StatusCode)
		}
	}
}

func TestUnknownHookAndBadRequests(t *testing.T) {
	f := newFixture(t, false)
	cases := []struct {
		name, hook string
		data       any
		code       string
	}{
		{"an unknown hook point", "source.find", map[string]any{"file": map[string]any{"ref": 1, "kind": "image"}, "reason": "asked"}, protocol.CodeUnsupported},
		{"data missing its files", "files.command", map[string]any{"command": "check-links-files", "scope": "files"}, protocol.CodeInvalid},
		{"an unknown command", "files.command", map[string]any{"command": "nope", "scope": "files", "files": []any{}}, protocol.CodeInvalid},
		{"an unknown action", "action", map[string]any{"place": "dialog", "view": viewID, "action": "nope"}, protocol.CodeNotFound},
		{"Tag them without the state", "action", map[string]any{"place": "dialog", "view": viewID, "action": actionTag}, protocol.CodeInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, lines := f.post(tc.hook, "en", tc.data)
			r := f.reply(lines, "filesCommandReply", nil)
			if status != http.StatusOK || r.Error == nil || r.Error.Code != tc.code {
				t.Errorf("status %d, reply %s; want 200 and %s", status, lines[len(lines)-1], tc.code)
			}
		})
	}
}

func get(t *testing.T, url, key string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	if key != "" {
		req.Header.Set("X-Smidja-Key", key)
	}
	req.Header.Set("X-Smidja-App", "explorer; profile=1; version=0.9.0")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}
