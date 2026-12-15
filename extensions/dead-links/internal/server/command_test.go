package server

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	deadlinks "smidja.app/extensions/dead-links"
	"smidja.app/extensions/kit/protocol"
)

// command is a call of Check links; on a folder, its one batch.
func command(scope string, files ...protocol.GivenFile) protocol.FilesCommand {
	if scope == "folder" {
		return batchOf(1, 1, files...)
	}
	return protocol.FilesCommand{Command: "check-links-files", Scope: scope, Files: files}
}

const testRun = "0b6e3f52-7c1d-4a8e-9f20-5d4c3b2a1e09"

// batchOf is batch index of count of the folder run testRun.
func batchOf(index, count int, files ...protocol.GivenFile) protocol.FilesCommand {
	if files == nil {
		files = []protocol.GivenFile{}
	}
	return protocol.FilesCommand{
		Command: "check-links", Scope: "folder", Files: files,
		Folder: &protocol.Folder{Path: "Refs/cats", Name: "cats", Files: 250},
		Batch:  &protocol.Batch{Run: testRun, Index: index, Count: count},
	}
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
	want := "Links checked: 4. Dead: 2, on pictures: 3. Could not check: 1."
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
// rest: each reply tags only its own call's files, an address met in both
// calls is asked and counted once, and the toast comes with the last batch, counting
// the whole run.
func TestBatchesAcrossCalls(t *testing.T) {
	f := newFixture(t, false)
	first := batchOf(1, 2, f.file(1, "/gone"), f.file(2, "/shared"))
	second := batchOf(2, 2, f.file(3, "/shared"), f.file(4, "/missing"))
	var a, b protocol.CommandReply
	_, lines := f.post("files.command", "en", first)
	f.reply(lines, "filesCommandReply", &a)
	_, lines = f.post("files.command", "en", second)
	f.reply(lines, "filesCommandReply", &b)
	if a.Tags == nil || !slices.Equal(a.Tags.Add[0].Refs, []int64{1}) || a.Toast != nil {
		t.Errorf("first batch answered %+v, want 1 tagged and no toast", a)
	}
	if b.Tags == nil || !slices.Equal(b.Tags.Add[0].Refs, []int64{4}) {
		t.Errorf("second batch tagged %+v, want 4", b.Tags)
	}
	want := "Links checked: 3. Dead: 2, on pictures: 2. Could not check: 0."
	if b.Toast == nil || b.Toast.Text != want {
		t.Errorf("the last toast %+v, want %q", b.Toast, want)
	}
	if f.hits.Load() != 5 {
		t.Errorf("the site was asked %d times, want 5 (/shared once, a dead one with HEAD and GET)", f.hits.Load())
	}
}

// A folder of no files is one batch of none.
func TestEmptyFolder(t *testing.T) {
	f := newFixture(t, false)
	_, lines := f.post("files.command", "en", batchOf(1, 1))
	var ok protocol.CommandReply
	r := f.reply(lines, "filesCommandReply", &ok)
	if r.Error != nil || ok.Toast == nil || ok.Tags != nil {
		t.Errorf("reply %s, want the toast that there is nothing to check", lines[len(lines)-1])
	}
}

// The tag the tool writes is the one its manifest declares, so the app
// makes it on first use.
func TestManifestDeclaresTheTag(t *testing.T) {
	raw, _ := deadlinks.Files.ReadFile("extension.json")
	var m struct {
		Tags []struct{ Name string } `json:"tags"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if len(m.Tags) != 1 || m.Tags[0].Name != DeadTag {
		t.Errorf("declared tags %+v, want %q", m.Tags, DeadTag)
	}
}
