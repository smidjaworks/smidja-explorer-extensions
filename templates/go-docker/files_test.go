package extension

import (
	"os"
	"testing"

	"smidja.app/extensions/kit/exttest"
)

func TestFilesAreValid(t *testing.T) {
	raw, err := os.ReadFile("icon.svg")
	if err != nil {
		t.Fatal(err)
	}
	exttest.CheckIcon(t, "icon.svg", raw)
	exttest.CheckLocales(t, Files)
	exttest.Load(t).CheckFiles(t, Files)
}

// README.md and CHANGELOG.md are what the marketplace lists: the changelog
// has the release notes of the manifest's version.
func TestDocs(t *testing.T) {
	exttest.CheckDocs(t, os.DirFS("."))
}
