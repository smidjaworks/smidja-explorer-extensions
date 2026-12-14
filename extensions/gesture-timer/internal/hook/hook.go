// Package hook is the extension's hook points: view, which answers the
// tab's settings (the search, the time for each picture, how many), and
// action, whose start answers the session's view, a canvas of the
// component timer handed the session and its words; done answers the
// pictures shown as files to open, and setup the settings again. The tool
// reads nothing of the library itself: the component asks the app for the
// pictures through the bridge (library.read, file.preview).
package hook

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"smidja.app/extensions/kit/protocol"
	"smidja.app/extensions/kit/serve"
	"smidja.app/extensions/kit/texts"
)

// The place, the views and the limits of a session.
const (
	placeSession = "session"
	maxCount     = 200 // the most pictures of a session: a files block's refs
	maxSearch    = 500
)

// times are the seconds a picture may stay.
var times = []int{30, 60, 120, 300}

// Hooks are the hook points served, for serve.Config.Hooks.
func Hooks(t *texts.Texts, log *slog.Logger) map[string]serve.Hook {
	h := &hooks{texts: t, log: log}
	return map[string]serve.Hook{"view": h.view, "action": h.action}
}

type hooks struct {
	texts *texts.Texts
	log   *slog.Logger
}

// session is what the owner set: the search, the seconds for each picture
// and how many.
type session struct {
	Search string `json:"search"`
	Each   int    `json:"each"`
	Count  int    `json:"count"`
}

// viewRequest is view's request data, the part this tool reads.
type viewRequest struct {
	Place string `json:"place"`
	State string `json:"state"`
}

// actionReply is action's reply, the part this tool answers with.
type actionReply struct {
	View *protocol.View `json:"view,omitempty"`
}

type block = map[string]any

func (h *hooks) view(w http.ResponseWriter, _ *http.Request, req protocol.Request, lang string) {
	var data viewRequest
	if err := json.Unmarshal(req.Data, &data); err != nil {
		serve.Fail(w, h.log, protocol.CodeInvalid, h.texts.Get(lang, "error.invalid", "why", err))
		return
	}
	if data.Place != placeSession {
		serve.Fail(w, h.log, protocol.CodeInvalid, h.texts.Get(lang, "error.place", "place", data.Place))
		return
	}
	protocol.WriteJSON(w, http.StatusOK, protocol.OK(h.setup(lang, kept(data.State))))
}

func (h *hooks) action(w http.ResponseWriter, _ *http.Request, req protocol.Request, lang string) {
	var data protocol.Action
	if err := json.Unmarshal(req.Data, &data); err != nil {
		serve.Fail(w, h.log, protocol.CodeInvalid, h.texts.Get(lang, "error.invalid", "why", err))
		return
	}
	s := kept(data.State)
	var v protocol.View
	switch data.Action {
	case "start":
		s = asked(data.Values)
		v = h.run(lang, s)
	case "done":
		v = h.done(lang, s, refsOf(data.Values["refs"]))
	case "setup":
		v = h.setup(lang, s)
	default:
		serve.Fail(w, h.log, protocol.CodeInvalid, h.texts.Get(lang, "error.action", "action", data.Action))
		return
	}
	protocol.WriteJSON(w, http.StatusOK, protocol.OK(actionReply{View: &v}))
}

// kept is the session the last view's state holds; the first one when it
// holds none.
func kept(state string) session {
	s := session{Each: 60, Count: 20}
	if state != "" {
		_ = json.Unmarshal([]byte(state), &s)
	}
	return within(s)
}

// asked is the session the form sent.
func asked(values map[string]any) session {
	s := session{Each: 60, Count: 20}
	if v, ok := values["search"].(string); ok {
		s.Search = v
	}
	if v, ok := values["time"].(string); ok {
		s.Each, _ = strconv.Atoi(v)
	}
	if v, ok := values["count"].(float64); ok {
		s.Count = int(v)
	}
	return within(s)
}

// within keeps a session inside its limits: a time of the four, 1 to 200
// pictures, a search the form could hold.
func within(s session) session {
	each := 60
	for _, t := range times {
		if s.Each == t {
			each = t
		}
	}
	s.Each = each
	s.Count = min(max(s.Count, 1), maxCount)
	s.Search = protocol.Clip(s.Search, maxSearch)
	return s
}

// refsOf are the pictures a session showed, as the component gave them:
// whole numbers above zero, once each, at most 200.
func refsOf(v any) []int64 {
	list, _ := v.([]any)
	seen := map[int64]bool{}
	refs := []int64{}
	for _, item := range list {
		f, ok := item.(float64)
		ref := int64(f)
		if !ok || ref < 1 || float64(ref) != f || seen[ref] || len(refs) == maxCount {
			continue
		}
		seen[ref] = true
		refs = append(refs, ref)
	}
	return refs
}

// state is a session as a view's state.
func state(s session) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// setup is the tab's first view: the session's settings and Start.
func (h *hooks) setup(lang string, s session) protocol.View {
	options := make([]block, 0, len(times))
	for _, t := range times {
		n := strconv.Itoa(t)
		options = append(options, block{"value": n, "label": h.texts.Get(lang, "time."+n)})
	}
	form := block{
		"type": "form", "id": "session",
		"fields": []block{
			{"name": "search", "kind": "text", "label": h.texts.Get(lang, "field.search"), "hint": h.texts.Get(lang, "field.search.hint"), "value": s.Search, "maxLength": maxSearch},
			{"name": "time", "kind": "segmented", "label": h.texts.Get(lang, "field.time"), "value": strconv.Itoa(s.Each), "options": options},
			{"name": "count", "kind": "number", "label": h.texts.Get(lang, "field.count"), "value": s.Count, "min": 1, "max": maxCount},
		},
		"submit": block{"id": "start", "label": h.texts.Get(lang, "action.start"), "variant": "primary"},
	}
	return protocol.View{ID: "setup", Title: h.texts.Get(lang, "view.setup"), State: state(s), Blocks: []any{form}}
}

// words are the component's words, in the request's language: the frame
// is closed, so it reads no locale file itself.
func (h *hooks) words(lang string) map[string]string {
	out := map[string]string{}
	for _, k := range []string{"loading", "none", "failed", "denied", "pause", "resume", "skip", "stop", "open", "of", "keys", "toast"} {
		out[k] = h.texts.Get(lang, "timer."+k)
	}
	return out
}

// run is the session's view: the component, handed the session and its
// words, and the way back.
func (h *hooks) run(lang string, s session) protocol.View {
	canvas := block{
		"type": "canvas", "id": "timer", "component": "timer",
		"data": block{"search": s.Search, "each": s.Each, "count": s.Count, "words": h.words(lang)},
	}
	back := block{"type": "actions", "items": []block{{"id": "setup", "label": h.texts.Get(lang, "action.back")}}}
	return protocol.View{ID: "run", Title: h.texts.Get(lang, "view.run"), State: state(s), Blocks: []any{canvas, back}}
}

// done is the view after a session: the pictures shown, to open one, and
// Another session.
func (h *hooks) done(lang string, s session, refs []int64) protocol.View {
	blocks := []any{block{"type": "text", "text": h.texts.Get(lang, "done.none")}}
	if len(refs) > 0 {
		blocks = []any{
			block{"type": "text", "text": h.texts.Get(lang, "done.text", "count", len(refs))},
			block{"type": "files", "refs": refs, "size": "medium"},
		}
	}
	blocks = append(blocks, block{"type": "actions", "items": []block{{"id": "setup", "label": h.texts.Get(lang, "action.again"), "variant": "primary"}}})
	return protocol.View{ID: "done", Title: h.texts.Get(lang, "view.done"), State: state(s), Blocks: blocks}
}
