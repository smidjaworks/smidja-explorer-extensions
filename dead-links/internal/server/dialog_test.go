package server

import (
	"encoding/json"
	"slices"
	"testing"

	"smidja.app/extensions/dead-links/internal/protocol"
)

func TestDialogView(t *testing.T) {
	f := newFixture(t, true)
	_, lines := f.post("files.command", "en", command("folder", f.file(1, "/gone"), f.file(2, "/alive"), f.file(3, "/missing", "/down")))
	var ok struct {
		Tags any             `json:"tags"`
		View json.RawMessage `json:"view"`
	}
	f.reply(lines, "filesCommandReply", &ok)
	if ok.Tags != nil || ok.View == nil {
		t.Fatalf("tags %v view %s; the dialog writes nothing until Tag them", ok.Tags, ok.View)
	}
	f.schema.Check(t, "view", []byte(ok.View))
	var v struct {
		ID     string           `json:"id"`
		State  string           `json:"state"`
		Blocks []map[string]any `json:"blocks"`
	}
	_ = json.Unmarshal(ok.View, &v)
	types := make([]string, len(v.Blocks))
	for i, b := range v.Blocks {
		types[i], _ = b["type"].(string)
	}
	if v.ID != viewID || v.State != "refs:1,3" || !slices.Equal(types, []string{"list", "notice", "actions"}) {
		t.Errorf("view %s state %q blocks %v", v.ID, v.State, types)
	}
}

func TestDialogWithNoDeadLinks(t *testing.T) {
	f := newFixture(t, true)
	_, lines := f.post("files.command", "en", command("files", f.file(1, "/alive")))
	var ok protocol.CommandReply
	f.reply(lines, "filesCommandReply", &ok)
	if ok.View == nil || len(ok.View.Blocks) != 2 {
		t.Errorf("view %+v, want a text and Close", ok.View)
	}
}

func TestDialogListsAtMostAHundred(t *testing.T) {
	f := newFixture(t, true)
	files := make([]protocol.GivenFile, 120)
	for i := range files {
		files[i] = f.file(int64(i+1), "/missing?n="+string(rune('a'+i%26))+string(rune('a'+i/26)))
	}
	_, lines := f.post("files.command", "en", command("folder", files...))
	var ok struct {
		View json.RawMessage `json:"view"`
	}
	f.reply(lines, "filesCommandReply", &ok)
	f.schema.Check(t, "view", []byte(ok.View))
}

func TestTagThem(t *testing.T) {
	f := newFixture(t, true)
	data := protocol.Action{Place: "dialog", View: viewID, Action: actionTag, State: "refs:1,3,7", Refs: []int64{1, 2, 3}}
	_, lines := f.post("action", "en", data)
	var ok protocol.ActionReply
	r := f.reply(lines, "actionReply", &ok)
	if r.Error != nil || ok.Tags == nil || !ok.Close {
		t.Fatalf("reply %s", lines[0])
	}
	if refs := ok.Tags.Add[0].Refs; !slices.Equal(refs, []int64{1, 3}) {
		t.Errorf("tagged %v, want 1 and 3: only the dialog's own files", refs)
	}
	_, lines = f.post("action", "en", protocol.Action{Place: "dialog", View: viewID, Action: actionClose})
	var closed protocol.ActionReply
	f.reply(lines, "actionReply", &closed)
	if !closed.Close || closed.Tags != nil {
		t.Errorf("Close answered %+v", closed)
	}
}

// The dialog comes with the last batch alone and lists the whole run's
// dead links; Tag them may name the run when its refs do not fit the state.
func TestDialogAfterBatches(t *testing.T) {
	f := newFixture(t, true)
	var a protocol.CommandReply
	_, lines := f.post("files.command", "en", batchOf(1, 2, f.file(1, "/gone"), f.file(2, "/alive")))
	f.reply(lines, "filesCommandReply", &a)
	if a.View != nil || a.Tags != nil || a.Toast != nil {
		t.Errorf("first batch answered %+v, want nothing", a)
	}
	var b protocol.CommandReply
	_, lines = f.post("files.command", "en", batchOf(2, 2, f.file(3, "/missing")))
	f.reply(lines, "filesCommandReply", &b)
	if b.View == nil || b.View.State != "refs:1,3" || b.View.Title != "Dead links: 2" {
		t.Fatalf("last batch's view %+v, want both batches' dead links", b.View)
	}
	_, lines = f.post("action", "en", protocol.Action{Place: "dialog", View: viewID, Action: actionTag, State: stateRun + testRun})
	var ok protocol.ActionReply
	f.reply(lines, "actionReply", &ok)
	if ok.Tags == nil || !slices.Equal(ok.Tags.Add[0].Refs, []int64{1, 3}) {
		t.Errorf("Tag them by the run tagged %+v, want 1 and 3", ok.Tags)
	}
}

func TestStateNamesTheRunWhenTooLong(t *testing.T) {
	refs := make([]int64, 2000)
	for i := range refs {
		refs[i] = int64(100000 + i)
	}
	if got := stateOf(refs, testRun); got != stateRun+testRun {
		t.Errorf("state %.40q..., want the run", got)
	}
	if got := stateOf(refs[:3], testRun); got != "refs:100000,100001,100002" {
		t.Errorf("state %q, want the refs", got)
	}
}
