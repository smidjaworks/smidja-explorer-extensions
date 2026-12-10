package exttest

import (
	"encoding/json"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"testing"
)

// iconMax is the most bytes of an icon file.
const iconMax = 64 << 10

var (
	// iconBad are what an icon the app shows safely never holds (manifest
	// §6): a script, an event attribute, an outside reference or
	// foreignObject.
	iconBad = []*regexp.Regexp{
		regexp.MustCompile(`(?i)<script`), regexp.MustCompile(`(?i)\son[a-z]+\s*=`),
		regexp.MustCompile(`(?i)foreignObject`), regexp.MustCompile(`(?i)href\s*=`),
		regexp.MustCompile(`(?i)url\(`),
	}
	viewBox = regexp.MustCompile(`viewBox="0 0 (\d+) (\d+)"`)
)

// CheckIcon fails the test unless the SVG icon named name, whose bytes are
// raw, is a picture the app shows safely (manifest §6): square, small, no
// script, event attribute, outside reference or foreignObject.
func CheckIcon(t testing.TB, name string, raw []byte) {
	t.Helper()
	if len(raw) > iconMax {
		t.Errorf("%s is %d bytes, at most 64 KiB", name, len(raw))
	}
	svg := string(raw)
	for _, bad := range iconBad {
		if bad.MatchString(svg) {
			t.Errorf("%s matches %s", name, bad)
		}
	}
	m := viewBox.FindStringSubmatch(svg)
	if m == nil {
		t.Fatalf("%s has no viewBox", name)
	}
	if m[1] != m[2] {
		t.Errorf("%s is %sx%s, not square", name, m[1], m[2])
	}
}

// CheckLocales fails the test unless every locales/*.json of fsys has the
// same keys as locales/en.json.
func CheckLocales(t testing.TB, fsys fs.FS) {
	t.Helper()
	words := readLocales(t, fsys)
	en, ok := words["en"]
	if !ok {
		t.Fatal("locales/en.json is missing")
	}
	for lang, m := range words {
		for key := range en {
			if _, ok := m[key]; !ok {
				t.Errorf("locales/%s.json lacks %q", lang, key)
			}
		}
		for key := range m {
			if _, ok := en[key]; !ok {
				t.Errorf("locales/%s.json has %q, which English lacks", lang, key)
			}
		}
	}
}

func readLocales(t testing.TB, fsys fs.FS) map[string]map[string]string {
	t.Helper()
	names, err := fs.Glob(fsys, "locales/*.json")
	if err != nil {
		t.Fatal(err)
	}
	words := map[string]map[string]string{}
	for _, name := range names {
		raw, err := fs.ReadFile(fsys, name)
		if err != nil {
			t.Fatal(err)
		}
		m := map[string]string{}
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		words[strings.TrimSuffix(path.Base(name), ".json")] = m
	}
	return words
}

// CheckFiles fails the test unless fsys's extension.json is a valid
// manifest and every locales/*.json a valid locales file.
func (s *Schema) CheckFiles(t testing.TB, fsys fs.FS) {
	t.Helper()
	raw, err := fs.ReadFile(fsys, "extension.json")
	if err != nil {
		t.Fatal(err)
	}
	s.Check(t, "manifest", raw)
	names, _ := fs.Glob(fsys, "locales/*.json")
	for _, name := range names {
		words, err := fs.ReadFile(fsys, name)
		if err != nil {
			t.Fatal(err)
		}
		s.Check(t, "locales", words)
	}
}
