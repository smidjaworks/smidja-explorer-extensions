package deadlinks

import (
	"os"
	"testing"

	"smidja.app/extensions/kit/exttest"
)

// The icon is a picture the app shows safely (manifest §6).
func TestIconIsSafe(t *testing.T) {
	raw, err := os.ReadFile("icon.svg")
	if err != nil {
		t.Fatal(err)
	}
	exttest.CheckIcon(t, "icon.svg", raw)
}

// README.md and CHANGELOG.md are what the marketplace lists: the changelog
// has the release notes of the manifest's version.
func TestDocs(t *testing.T) {
	exttest.CheckDocs(t, os.DirFS("."))
}

// Every English key is in every other language, and no other.
func TestLocalesHaveTheSameKeys(t *testing.T) {
	exttest.CheckLocales(t, Files)
}
