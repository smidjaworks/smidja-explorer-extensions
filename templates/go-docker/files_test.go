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
