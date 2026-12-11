package exttest

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// The marketplace's limits on what it reads from a package for people
// (its docs/formats.md §3, decision 0015).
const (
	readmeMax = 128 << 10
	notesMax  = 4 << 10
)

// heading is a Markdown heading: its level and its text.
var heading = regexp.MustCompile(`^(#{1,6})[ \t]+(.*?)[ \t#]*$`)

// CheckDocs fails the test unless the extension's folder fsys has a
// README.md the marketplace lists (UTF-8, at most 128 KiB) and a
// CHANGELOG.md with a section for the manifest's version, not empty and at
// most 4 KiB: the release notes the app shows on Updates.
func CheckDocs(t testing.TB, fsys fs.FS) {
	t.Helper()
	readme, err := fs.ReadFile(fsys, "README.md")
	switch {
	case err != nil:
		t.Errorf("README.md: %v", err)
	case len(readme) > readmeMax || !utf8.Valid(readme):
		t.Errorf("README.md is over %d KiB or not UTF-8", readmeMax>>10)
	}
	var m struct{ Version string }
	raw, err := fs.ReadFile(fsys, "extension.json")
	if err == nil {
		err = json.Unmarshal(raw, &m)
	}
	if err != nil {
		t.Fatalf("extension.json: %v", err)
	}
	changelog, err := fs.ReadFile(fsys, "CHANGELOG.md")
	if err == nil {
		err = checkNotes(changelog, m.Version)
	}
	if err != nil {
		t.Errorf("CHANGELOG.md: %v", err)
	}
}

func checkNotes(changelog []byte, version string) error {
	if !utf8.Valid(changelog) {
		return errors.New("not UTF-8")
	}
	notes, ok := Notes(string(changelog), version)
	switch {
	case !ok || notes == "":
		return fmt.Errorf("no section for %s under a heading such as \"## %s\"", version, version)
	case len(notes) > notesMax:
		return fmt.Errorf("the section for %s is over %d KiB", version, notesMax>>10)
	}
	return nil
}

// Notes is the body under the first heading of changelog naming version
// ("## 1.2.0", "## [1.2.0] - 2026-12-10", "## v1.2.0") up to the next
// heading of its level or higher, trimmed, as the marketplace reads it;
// ok is false when no heading names it.
func Notes(changelog, version string) (notes string, ok bool) {
	level := 0
	var body []string
	for _, line := range strings.Split(strings.ReplaceAll(changelog, "\r\n", "\n"), "\n") {
		m := heading.FindStringSubmatch(line)
		switch {
		case level == 0 && m != nil && names(m[2], version):
			level = len(m[1])
		case level == 0:
		case m != nil && len(m[1]) <= level:
			return strings.TrimSpace(strings.Join(body, "\n")), true
		default:
			body = append(body, line)
		}
	}
	return strings.TrimSpace(strings.Join(body, "\n")), level > 0
}

// names says whether a heading's text starts with version: bare, with a
// "v", or in brackets.
func names(text, version string) bool {
	first, _, _ := strings.Cut(strings.TrimSpace(text), " ")
	if inner, ok := strings.CutPrefix(first, "["); ok {
		first, _, _ = strings.Cut(inner, "]")
	}
	return strings.TrimPrefix(first, "v") == version
}
