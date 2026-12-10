// Package hook is the extension's hook points: files.command, whose one
// command, count, answers a toast with the number of files given.
package hook

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"smidja.app/extensions/kit/protocol"
	"smidja.app/extensions/kit/serve"
	"smidja.app/extensions/kit/texts"
)

// Hooks are the hook points served, for serve.Config.Hooks.
func Hooks(t *texts.Texts, log *slog.Logger) map[string]serve.Hook {
	h := &hooks{texts: t, log: log}
	return map[string]serve.Hook{"files.command": h.command}
}

type hooks struct {
	texts *texts.Texts
	log   *slog.Logger
}

func (h *hooks) command(w http.ResponseWriter, _ *http.Request, req protocol.Request, lang string) {
	var data protocol.FilesCommand
	if err := json.Unmarshal(req.Data, &data); err != nil {
		serve.Fail(w, h.log, protocol.CodeInvalid, h.texts.Get(lang, "error.invalid", "why", err))
		return
	}
	switch {
	case data.Command != "count":
		serve.Fail(w, h.log, protocol.CodeInvalid, h.texts.Get(lang, "error.command", "command", data.Command))
	case data.Files == nil:
		serve.Fail(w, h.log, protocol.CodeInvalid, h.texts.Get(lang, "error.nofiles"))
	default:
		toast := &protocol.Toast{Text: h.texts.Get(lang, "toast.count", "files", len(data.Files))}
		protocol.WriteJSON(w, http.StatusOK, protocol.OK(protocol.CommandReply{Toast: toast}))
	}
}
