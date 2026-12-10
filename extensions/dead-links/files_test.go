package deadlinks

import (
	"encoding/json"
	"os"
	"regexp"
	"testing"
)

// The icon is a picture the app shows safely (manifest §6): square, small,
// no script, event attribute, outside reference or foreignObject.
func TestIconIsSafe(t *testing.T) {
	raw, err := os.ReadFile("icon.svg")
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) > 64<<10 {
		t.Errorf("icon.svg is %d bytes, at most 64 KiB", len(raw))
	}
	svg := string(raw)
	for _, bad := range []string{`(?i)<script`, `(?i)\son[a-z]+\s*=`, `(?i)foreignObject`, `(?i)href\s*=`, `(?i)url\(`} {
		if regexp.MustCompile(bad).MatchString(svg) {
			t.Errorf("icon.svg matches %s", bad)
		}
	}
	if !regexp.MustCompile(`viewBox="0 0 (\d+) (\d+)"`).MatchString(svg) {
		t.Fatal("icon.svg has no viewBox")
	}
	m := regexp.MustCompile(`viewBox="0 0 (\d+) (\d+)"`).FindStringSubmatch(svg)
	if m[1] != m[2] {
		t.Errorf("icon.svg is %sx%s, not square", m[1], m[2])
	}
}

// Every English key is in Czech too.
func TestLocalesHaveTheSameKeys(t *testing.T) {
	words := map[string]map[string]string{}
	for _, lang := range []string{"en", "cs"} {
		raw, err := Files.ReadFile("locales/" + lang + ".json")
		if err != nil {
			t.Fatal(err)
		}
		m := map[string]string{}
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		words[lang] = m
	}
	for key := range words["en"] {
		if _, ok := words["cs"][key]; !ok {
			t.Errorf("locales/cs.json lacks %q", key)
		}
	}
	for key := range words["cs"] {
		if _, ok := words["en"][key]; !ok {
			t.Errorf("locales/cs.json has %q, which English lacks", key)
		}
	}
}
