package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"

	"smidja.app/extensions/kit/protocol"
)

func (s *server) action(w http.ResponseWriter, _ *http.Request, req protocol.Request, lang string) {
	var data protocol.Action
	if err := json.Unmarshal(req.Data, &data); err != nil {
		s.fail(w, protocol.CodeInvalid, s.Texts.Get(lang, "error.invalid", "why", err))
		return
	}
	if data.Action == "" || data.View == "" {
		s.fail(w, protocol.CodeInvalid, s.Texts.Get(lang, "error.invalid", "why", errors.New("action and view are required")))
		return
	}
	switch data.Action {
	case actionClose:
		protocol.WriteJSON(w, http.StatusOK, protocol.OK(protocol.ActionReply{Close: true}))
	case actionTag:
		s.tagThem(w, data, lang)
	default:
		s.fail(w, protocol.CodeNotFound, s.Texts.Get(lang, "error.action", "action", data.Action))
	}
}

// tagThem tags the dead links' files kept in the view's state, of those
// the dialog was given, and closes the dialog.
func (s *server) tagThem(w http.ResponseWriter, data protocol.Action, lang string) {
	refs, ok := s.stateRefs(data.State)
	if !ok {
		s.fail(w, protocol.CodeInvalid, s.Texts.Get(lang, "error.invalid", "why", errors.New("the view's state is not this tool's")))
		return
	}
	if len(data.Refs) > 0 {
		refs = slices.DeleteFunc(refs, func(r int64) bool { return !slices.Contains(data.Refs, r) })
	}
	reply := protocol.ActionReply{Close: true, Toast: &protocol.Toast{Text: s.Texts.Get(lang, "toast.tagged", "tag", DeadTag, "files", len(refs))}}
	if len(refs) > 0 {
		reply.Tags = tagWrite(refs)
	}
	protocol.WriteJSON(w, http.StatusOK, protocol.OK(reply))
}

// stateRefs answers the dead files a dialog's state names: its refs, or
// those of the run it names.
func (s *server) stateRefs(state string) ([]int64, bool) {
	if run, ok := strings.CutPrefix(state, stateRun); ok {
		return s.runs.refs(run)
	}
	return refsOf(state)
}
