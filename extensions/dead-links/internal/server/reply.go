package server

import (
	"strconv"
	"strings"

	"smidja.app/extensions/dead-links/internal/linkcheck"
	"smidja.app/extensions/kit/protocol"
)

// listMax is the most rows of the core list block.
const listMax = 100

// The dialog's view and its actions.
const (
	viewID       = "dead-links"
	actionTag    = "tag-them"
	actionClose  = "close"
	statePrefix  = "refs:"
	stateRefsSep = ","
	stateRun     = "run:"
	// stateMax is the most a view's state holds; past it the state names
	// the run and the refs stay in the tool.
	stateMax = 8192
)

// deadLink is one dead address of one file.
type deadLink struct {
	file   protocol.GivenFile
	url    string
	reason string
}

// outcome is what one call, or a whole run, found: each address once, with
// its verdict, and the files of the dead ones. A dead address of several
// files is a row for each: dead holds at most listMax of the rows.
type outcome struct {
	verdicts map[string]linkcheck.Verdict
	rows     int
	dead     []deadLink
	deadRefs []int64
}

// count is how many addresses got the verdict.
func (o outcome) count(v linkcheck.Verdict) int {
	n := 0
	for _, got := range o.verdicts {
		if got == v {
			n++
		}
	}
	return n
}

func outcomeOf(l links, results []linkcheck.Result) outcome {
	o := outcome{verdicts: make(map[string]linkcheck.Verdict, len(results))}
	seen := map[int64]bool{}
	for _, r := range results {
		o.verdicts[r.URL] = r.Verdict
		if r.Verdict != linkcheck.Dead {
			continue
		}
		for _, f := range l.files[r.URL] {
			o.rows++
			if len(o.dead) < listMax {
				o.dead = append(o.dead, deadLink{file: f, url: r.URL, reason: r.Reason})
			}
			if !seen[f.Ref] {
				seen[f.Ref] = true
				o.deadRefs = append(o.deadRefs, f.Ref)
			}
		}
	}
	return o
}

// commandReply answers one call of a run. M1 tags the call's own dead
// files at every batch, and the toast, of the whole run, comes with the
// last; the dialog (M1b) comes with the last batch alone, as the app takes
// a toast or a view only from it.
func (s *server) commandReply(batch, total outcome, last bool, run, lang string) protocol.CommandReply {
	var reply protocol.CommandReply
	if !s.Dialog && len(batch.deadRefs) > 0 {
		reply.Tags = tagWrite(batch.deadRefs)
	}
	switch {
	case !last:
		// An earlier batch of a run: its tags alone.
	case len(total.verdicts) == 0:
		reply.Toast = &protocol.Toast{Text: s.Texts.Get(lang, "toast.none")}
	case s.Dialog:
		reply.View = s.dialog(total, run, lang)
	default:
		reply.Toast = &protocol.Toast{Text: s.summary(total, lang)}
	}
	return reply
}

func (s *server) summary(o outcome, lang string) string {
	return protocol.Clip(s.Texts.Get(lang, "toast.summary",
		"links", len(o.verdicts), "dead", o.count(linkcheck.Dead), "files", len(o.deadRefs), "unknown", o.count(linkcheck.Unknown)), 500)
}

func tagWrite(refs []int64) *protocol.TagWrite {
	return &protocol.TagWrite{Add: []protocol.TagPair{{Refs: refs, Names: []string{DeadTag}}}}
}

// dialog is the view of the dead links (M1b), following the use case's
// dead-links.view.json: the links, then Tag them and Close in the foot.
func (s *server) dialog(o outcome, run, lang string) *protocol.View {
	v := &protocol.View{ID: viewID, Title: s.Texts.Get(lang, "view.title", "dead", o.count(linkcheck.Dead)), State: stateOf(o.deadRefs, run)}
	if len(o.dead) == 0 {
		v.Blocks = append(v.Blocks, protocol.TextBlock{Type: "text", Text: s.Texts.Get(lang, "view.none")})
	} else {
		v.Blocks = append(v.Blocks, s.list(o.dead, lang))
	}
	if more := o.rows - len(o.dead); more > 0 {
		v.Blocks = append(v.Blocks, protocol.TextBlock{Type: "text", Muted: true, Text: s.Texts.Get(lang, "view.more", "more", more)})
	}
	if unknown := o.count(linkcheck.Unknown); unknown > 0 {
		v.Blocks = append(v.Blocks, protocol.NoticeBlock{Type: "notice", Tone: "info", Text: s.Texts.Get(lang, "view.unknown", "unknown", unknown)})
	}
	v.Blocks = append(v.Blocks, s.buttons(len(o.dead) > 0, lang))
	return v
}

func (s *server) list(dead []deadLink, lang string) protocol.ListBlock {
	b := protocol.ListBlock{Type: "list", ID: "links"}
	for i, d := range dead[:min(len(dead), listMax)] {
		b.Items = append(b.Items, protocol.ListItem{
			ID:     "l" + strconv.Itoa(i),
			Title:  protocol.Clip(d.url, 500),
			Detail: protocol.Clip(d.file.Name, 500),
			Ref:    d.file.Ref,
			Status: &protocol.Status{Tone: "error", Text: protocol.Clip(s.Texts.Get(lang, "answer."+answerKey(d.reason)), 60)},
		})
	}
	return b
}

func answerKey(reason string) string {
	switch reason {
	case linkcheck.ReasonGone:
		return "410"
	case linkcheck.ReasonNoHost:
		return "dns"
	case linkcheck.ReasonRefused:
		return "refused"
	}
	return "404"
}

func (s *server) buttons(anyDead bool, lang string) protocol.ActionsBlock {
	b := protocol.ActionsBlock{Type: "actions", Align: "end"}
	if anyDead {
		b.Items = append(b.Items, protocol.ActionItem{ID: actionTag, Label: protocol.Clip(s.Texts.Get(lang, "view.tag", "tag", DeadTag), 60), Variant: "primary"})
	}
	b.Items = append(b.Items, protocol.ActionItem{ID: actionClose, Label: s.Texts.Get(lang, "view.close")})
	return b
}

// stateOf keeps the dead files' refs in the view's state, so Tag them
// needs nothing kept in the tool; when they do not fit, and the call was
// a batch of a run, the state names the run, whose refs the tool keeps.
func stateOf(refs []int64, run string) string {
	parts := make([]string, len(refs))
	for i, r := range refs {
		parts[i] = strconv.FormatInt(r, 10)
	}
	state := statePrefix + strings.Join(parts, stateRefsSep)
	if len(state) > stateMax && run != "" {
		return stateRun + run
	}
	return state
}

func refsOf(state string) ([]int64, bool) {
	rest, ok := strings.CutPrefix(state, statePrefix)
	if !ok {
		return nil, false
	}
	var refs []int64
	for p := range strings.SplitSeq(rest, stateRefsSep) {
		if p == "" {
			continue
		}
		r, err := strconv.ParseInt(p, 10, 64)
		if err != nil {
			return nil, false
		}
		refs = append(refs, r)
	}
	return refs, true
}
