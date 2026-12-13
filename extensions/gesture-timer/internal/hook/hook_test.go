package hook_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	extension "smidja.app/extensions/gesture-timer"
	"smidja.app/extensions/gesture-timer/internal/hook"
	"smidja.app/extensions/kit/exttest"
	"smidja.app/extensions/kit/protocol"
	"smidja.app/extensions/kit/serve"
)

const key = "k-gesture"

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

// view is a view as the tests read it.
type view struct {
	ID     string           `json:"id"`
	State  string           `json:"state"`
	Blocks []map[string]any `json:"blocks"`
}

// act sends an action of the session's place and reads the view it
// answers with, checked against the schema.
func act(t *testing.T, s *exttest.Schema, srv *httptest.Server, data protocol.Action) view {
	t.Helper()
	data.Place = "session"
	var ok struct {
		View view `json:"view"`
	}
	_, lines := s.Call(t, srv.URL, key, "action", "en", data)
	if r := s.Reply(t, lines, "actionReply", &ok); r.Error != nil {
		t.Fatalf("reply %s", lines[len(lines)-1])
	}
	return ok.View
}

func TestTheTabStartsWithTheSettings(t *testing.T) {
	s, srv := exttest.Load(t), server(t)
	var v view
	_, lines := s.Call(t, srv.URL, key, "view", "en", map[string]any{"place": "session", "why": "shown"})
	if r := s.Reply(t, lines, "view", &v); r.Error != nil || v.ID != "setup" || len(v.Blocks) != 1 || v.Blocks[0]["type"] != "form" {
		t.Fatalf("reply %s", lines[len(lines)-1])
	}
	submit, _ := v.Blocks[0]["submit"].(map[string]any)
	if submit["id"] != "start" {
		t.Errorf("the form's submit: %v", submit)
	}
}

func TestStartHandsTheComponentItsSession(t *testing.T) {
	s, srv := exttest.Load(t), server(t)
	v := act(t, s, srv, protocol.Action{View: "setup", Action: "start", Values: map[string]any{"search": "tag:figure", "time": "120", "count": 12}})
	if v.ID != "run" || len(v.Blocks) != 2 || v.Blocks[0]["type"] != "canvas" || v.Blocks[0]["component"] != "timer" {
		t.Fatalf("the view: %+v", v)
	}
	data, _ := v.Blocks[0]["data"].(map[string]any)
	words, _ := data["words"].(map[string]any)
	if data["search"] != "tag:figure" || data["each"] != float64(120) || data["count"] != float64(12) || words["pause"] != "Pause" {
		t.Errorf("the component's data: %v", data)
	}
	if !strings.Contains(v.State, `"each":120`) {
		t.Errorf("the state: %s", v.State)
	}
	// A time that is none of the four and a count past the limits are brought inside them.
	v = act(t, s, srv, protocol.Action{View: "setup", Action: "start", Values: map[string]any{"time": "7", "count": 5000}})
	data, _ = v.Blocks[0]["data"].(map[string]any)
	if data["each"] != float64(60) || data["count"] != float64(200) {
		t.Errorf("outside the limits: %v", data)
	}
}

func TestDoneShowsThePicturesDrawn(t *testing.T) {
	s, srv := exttest.Load(t), server(t)
	state := `{"search":"tag:figure","each":30,"count":3}`
	v := act(t, s, srv, protocol.Action{View: "run", Action: "done", State: state, Values: map[string]any{"refs": []any{7, 9, 7, -1, 2.5, "x"}}})
	if v.ID != "done" || len(v.Blocks) != 3 || v.Blocks[1]["type"] != "files" {
		t.Fatalf("the view: %+v", v)
	}
	if refs, _ := json.Marshal(v.Blocks[1]["refs"]); string(refs) != "[7,9]" {
		t.Errorf("the refs: %s", refs)
	}
	if v.State != state {
		t.Errorf("the state: %s", v.State)
	}
	none := act(t, s, srv, protocol.Action{View: "run", Action: "done"})
	if len(none.Blocks) != 2 || none.Blocks[0]["type"] != "text" {
		t.Errorf("a session of no pictures: %+v", none)
	}
	again := act(t, s, srv, protocol.Action{View: "done", Action: "setup", State: state})
	fields, _ := again.Blocks[0]["fields"].([]any)
	first, _ := fields[0].(map[string]any)
	if again.ID != "setup" || first["value"] != "tag:figure" {
		t.Errorf("the settings after a session: %+v", again)
	}
}

func TestErrors(t *testing.T) {
	s, srv := exttest.Load(t), server(t)
	cases := []struct {
		name, hook string
		data       any
		code       string
	}{
		{"an unknown hook point", "files.command", map[string]any{"command": "x", "scope": "files", "files": []any{}}, protocol.CodeUnsupported},
		{"an unknown action", "action", map[string]any{"place": "session", "view": "setup", "action": "nope"}, protocol.CodeInvalid},
		{"an unknown place", "view", map[string]any{"place": "other", "why": "shown"}, protocol.CodeInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, lines := s.Call(t, srv.URL, key, tc.hook, "cs", tc.data)
			r := s.Reply(t, lines, "actionReply", nil)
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

// The component is one document that loads nothing from outside its frame:
// the app's policy would refuse it anyway, and a component that asked would
// only show broken.
func TestTheComponentLoadsNothingFromOutside(t *testing.T) {
	raw, err := os.ReadFile("../../ui/timer/index.html")
	if err != nil {
		t.Fatal(err)
	}
	page := string(raw)
	for _, banned := range []string{"http://", "https://", "fetch(", "XMLHttpRequest", "WebSocket", "<link", " src=\"", "import("} {
		if strings.Contains(page, banned) {
			t.Errorf("the component holds %q", banned)
		}
	}
}
