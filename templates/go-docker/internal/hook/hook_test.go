package hook_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	extension "smidja.app/extensions/go-docker-template"
	"smidja.app/extensions/go-docker-template/internal/hook"
	"smidja.app/extensions/kit/exttest"
	"smidja.app/extensions/kit/protocol"
	"smidja.app/extensions/kit/serve"
)

const key = "k-template"

func server(t *testing.T) *httptest.Server {
	t.Helper()
	tx, manifest, err := serve.Load(extension.Files)
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.DiscardHandler)
	srv := httptest.NewServer(serve.Handler(serve.Config{Key: key, Manifest: manifest, Texts: tx, Log: log, Hooks: hook.Hooks(tx, log)}))
	t.Cleanup(srv.Close)
	return srv
}

func TestCount(t *testing.T) {
	s, srv := exttest.Load(t), server(t)
	files := []protocol.GivenFile{{Ref: 1, Kind: "image"}, {Ref: 2, Kind: "image"}}
	var ok protocol.CommandReply
	_, lines := s.Call(t, srv.URL, key, "files.command", "en", protocol.FilesCommand{Command: "count", Scope: "files", Files: files})
	if r := s.Reply(t, lines, "filesCommandReply", &ok); r.Error != nil || ok.Toast == nil || ok.Toast.Text != "Files given: 2." {
		t.Errorf("reply %s", lines[len(lines)-1])
	}
}

func TestErrors(t *testing.T) {
	s, srv := exttest.Load(t), server(t)
	cases := []struct {
		name, hook string
		data       any
		code       string
	}{
		{"an unknown hook point", "action", map[string]any{"place": "dialog", "view": "v", "action": "a"}, protocol.CodeUnsupported},
		{"an unknown command", "files.command", map[string]any{"command": "nope", "scope": "files", "files": []any{}}, protocol.CodeInvalid},
		{"data missing its files", "files.command", map[string]any{"command": "count", "scope": "files"}, protocol.CodeInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, lines := s.Call(t, srv.URL, key, tc.hook, "cs", tc.data)
			r := s.Reply(t, lines, "filesCommandReply", nil)
			if status != http.StatusOK || r.Error == nil || r.Error.Code != tc.code {
				t.Errorf("status %d, reply %s; want 200 and %s", status, lines[len(lines)-1], tc.code)
			}
		})
	}
}

func TestKeyRefused(t *testing.T) {
	srv := server(t)
	res, err := http.Get(srv.URL + "/extension")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("no key: status %d, want 401", res.StatusCode)
	}
}
