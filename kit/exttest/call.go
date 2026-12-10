package exttest

import (
	"bufio"
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"smidja.app/extensions/kit/protocol"
)

// Envelope is a call's request as smidja explorer sends it.
func Envelope(hook, lang string, data any) map[string]any {
	return map[string]any{
		"protocol": 1,
		"app":      map[string]any{"id": "explorer", "name": "smidja explorer", "version": "0.9.0", "profile": 1},
		"call":     map[string]any{"id": "6f1c2a4e-8b0d-4c39-9e57-2d1f0a6b7c11", "hook": hook, "attempt": 1, "at": "2026-12-10T09:00:00Z"},
		"language": lang,
		"data":     data,
	}
}

// Call posts a call to the extension at base with key, the envelope first
// checked against the schema, and answers the status and the reply's
// lines: one for a JSON reply, the progress lines and the reply for ndjson.
func (s *Schema) Call(t testing.TB, base, key, hook, lang string, data any) (int, [][]byte) {
	t.Helper()
	env := Envelope(hook, lang, data)
	s.Check(t, "request", env)
	body, _ := json.Marshal(env)
	req, _ := http.NewRequest(http.MethodPost, base+"/hooks/"+hook, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Smidja-Key", key)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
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

// Reply checks the last line as a reply envelope and its ok as the
// definition def (e.g. "filesCommandReply"), decodes ok into out when out
// is not nil, and answers the envelope.
func (s *Schema) Reply(t testing.TB, lines [][]byte, def string, out any) protocol.Reply {
	t.Helper()
	if len(lines) == 0 {
		t.Fatal("no reply")
	}
	last := lines[len(lines)-1]
	s.Check(t, "reply", last)
	var env struct {
		protocol.Reply
		OK json.RawMessage `json:"ok"`
	}
	if err := json.Unmarshal(last, &env); err != nil {
		t.Fatal(err)
	}
	if env.OK != nil {
		s.Check(t, def, []byte(env.OK))
		if out != nil {
			_ = json.Unmarshal(env.OK, out)
		}
	}
	return env.Reply
}
