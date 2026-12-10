package server

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"smidja.app/extensions/dead-links/internal/protocol"
)

func command(scope string, files ...protocol.GivenFile) protocol.FilesCommand {
	return protocol.FilesCommand{Command: "check-links", Scope: scope, Files: files}
}

func TestCheckLinksTagsAndToasts(t *testing.T) {
	f := newFixture(t, false)
	files := []protocol.GivenFile{
		f.file(1, "/alive"),
		f.file(2, "/gone", "/alive"),
		f.file(3, "/missing"),
		f.file(4, "/down"),
		{Ref: 5, Kind: "image", Held: true},
		{Ref: 6, Kind: "image", Sidecars: []protocol.Sidecar{{Name: "a.json", PostURL: f.site.URL + "/missing"}}},
	}
	_, lines := f.post("files.command", "en", command("folder", files...))
	var ok protocol.CommandReply
	r := f.reply(lines, "filesCommandReply", &ok)
	if r.Error != nil {
		t.Fatalf("error %+v", r.Error)
	}
	if ok.Tags == nil || len(ok.Tags.Add) != 1 {
		t.Fatalf("tags %+v", ok.Tags)
	}
	got := ok.Tags.Add[0]
	slices.Sort(got.Refs)
	if !slices.Equal(got.Refs, []int64{2, 3, 6}) || !slices.Equal(got.Names, []string{DeadTag}) {
		t.Errorf("tagged %v with %v, want 2, 3, 6 with %q", got.Refs, got.Names, DeadTag)
	}
	want := "Links checked: 4. Dead: 3, on pictures: 3. Could not check: 1."
	if ok.Toast == nil || ok.Toast.Text != want || ok.View != nil {
		t.Errorf("toast %+v view %v, want %q and no view", ok.Toast, ok.View, want)
	}
}

func TestProgressLines(t *testing.T) {
	f := newFixture(t, false)
	_, lines := f.post("files.command", "en", command("files", f.file(1, "/a"), f.file(2, "/b"), f.file(3, "/c")))
	if len(lines) < 3 {
		t.Fatalf("%d lines, want progress lines and the reply", len(lines))
	}
	var last protocol.Progress
	for i, line := range lines[:len(lines)-1] {
		f.schema.Check(t, "progressLine", line)
		var p protocol.ProgressLine
		_ = json.Unmarshal(line, &p)
		if p.Progress.Total != 3 || p.Progress.Done < last.Done || (i == 0 && p.Progress.Done != 0) {
			t.Errorf("line %d: %+v after %+v", i, p.Progress, last)
		}
		last = p.Progress
	}
	if last.Done != 3 || last.Text != "Links checked: 3 of 3" {
		t.Errorf("the last progress %+v, want 3 of 3", last)
	}
	f.reply(lines, "filesCommandReply", nil)
}

func TestCzechReply(t *testing.T) {
	f := newFixture(t, false)
	_, lines := f.post("files.command", "cs", command("files", f.file(1, "/gone")))
	var ok protocol.CommandReply
	f.reply(lines, "filesCommandReply", &ok)
	if ok.Toast == nil || !strings.HasPrefix(ok.Toast.Text, "Zkontrolované odkazy: 1. Nefunkční: 1") {
		t.Errorf("toast %+v, want Czech", ok.Toast)
	}
}

func TestNothingToCheck(t *testing.T) {
	f := newFixture(t, false)
	plain := protocol.GivenFile{Ref: 9, Kind: "image", Sources: &protocol.Sources{Posts: []protocol.Post{{Site: "x", URL: "ftp://old.example/a"}}}}
	_, lines := f.post("files.command", "en", command("files", plain))
	var ok protocol.CommandReply
	f.reply(lines, "filesCommandReply", &ok)
	if ok.Tags != nil || ok.Toast == nil || !strings.Contains(ok.Toast.Text, "None of these pictures") {
		t.Errorf("reply %+v, want only the toast that there is nothing to check", ok)
	}
}

// The app sends a folder's files max at a time and calls again for the
// rest: each reply names only its own call's files, and an address met in
// both calls is asked once.
func TestBatchesAcrossCalls(t *testing.T) {
	f := newFixture(t, false)
	first := command("folder", f.file(1, "/gone"), f.file(2, "/shared"))
	second := command("folder", f.file(3, "/shared"), f.file(4, "/missing"))
	var a, b protocol.CommandReply
	_, lines := f.post("files.command", "en", first)
	f.reply(lines, "filesCommandReply", &a)
	_, lines = f.post("files.command", "en", second)
	f.reply(lines, "filesCommandReply", &b)
	if a.Tags == nil || !slices.Equal(a.Tags.Add[0].Refs, []int64{1}) {
		t.Errorf("first call tagged %+v, want 1", a.Tags)
	}
	if b.Tags == nil || !slices.Equal(b.Tags.Add[0].Refs, []int64{4}) {
		t.Errorf("second call tagged %+v, want 4", b.Tags)
	}
	if f.hits.Load() != 3 {
		t.Errorf("the site was asked %d times, want 3 (/shared once)", f.hits.Load())
	}
}
