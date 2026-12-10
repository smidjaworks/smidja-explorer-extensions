package serve_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"smidja.app/extensions/kit/exttest"
	"smidja.app/extensions/kit/protocol"
	"smidja.app/extensions/kit/serve"
)

const key = "k-serve"

var files = fstest.MapFS{
	"extension.json":  {Data: []byte(`{"protocol":[1],"app":"explorer","profile":[1],"id":"x","version":"0.1.0","name":"%name%","about":"%about%","hooks":["files.command"],"run":{"runtime":"docker"}}`)},
	"locales/en.json": {Data: []byte(`{"name":"X","about":"An extension.","error.key":"No key.","error.invalid":"Not understood: {why}.","error.hook":"Not served: {hook}."}`)},
}

func server(t *testing.T) *httptest.Server {
	t.Helper()
	tx, manifest, err := serve.Load(files)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(manifest), "run") || strings.Contains(string(manifest), "%") {
		t.Errorf("served manifest %s keeps run or a %%key%%", manifest)
	}
	srv := httptest.NewServer(serve.Handler(serve.Config{
		Key: key, Manifest: manifest, Texts: tx,
		Hooks: map[string]serve.Hook{"files.command": func(w http.ResponseWriter, _ *http.Request, _ protocol.Request, lang string) {
			protocol.WriteJSON(w, http.StatusOK, protocol.OK(protocol.CommandReply{Toast: &protocol.Toast{Text: lang}}))
		}},
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestHooksAndErrors(t *testing.T) {
	s, srv := exttest.Load(t), server(t)
	var ok protocol.CommandReply
	_, lines := s.Call(t, srv.URL, key, "files.command", "cs", map[string]any{"command": "c", "scope": "app"})
	if r := s.Reply(t, lines, "filesCommandReply", &ok); r.Error != nil || ok.Toast == nil || ok.Toast.Text != "cs" {
		t.Errorf("served hook: %s", lines[len(lines)-1])
	}
	_, lines = s.Call(t, srv.URL, key, "action", "en", map[string]any{"place": "dialog", "view": "v", "action": "a"})
	if r := s.Reply(t, lines, "actionReply", nil); r.Error == nil || r.Error.Code != protocol.CodeUnsupported {
		t.Errorf("a hook not served: %s", lines[len(lines)-1])
	}
}

func TestKeyRefused(t *testing.T) {
	srv := server(t)
	for _, k := range []string{"", "wrong"} {
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/extension", nil)
		req.Header.Set("X-Smidja-Key", k)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("key %q: status %d, want 401", k, res.StatusCode)
		}
	}
}

func TestBadEnvelope(t *testing.T) {
	srv := server(t)
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/hooks/files.command", strings.NewReader(`{"protocol":2}`))
	req.Header.Set("X-Smidja-Key", key)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var r protocol.Reply
	_ = json.NewDecoder(res.Body).Decode(&r)
	if res.StatusCode != http.StatusOK || r.Error == nil || r.Error.Code != protocol.CodeInvalid {
		t.Errorf("status %d, error %+v; want 200 and invalid", res.StatusCode, r.Error)
	}
}
