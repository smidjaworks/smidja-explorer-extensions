package exttest

import "testing"

func TestNotes(t *testing.T) {
	changelog := "# Changelog\n\n## [0.2.0] - 2026-12-12\n\n- Later.\n\n## 0.1.0\n\n### Added\n\n- First.\n"
	for version, want := range map[string]string{"0.2.0": "- Later.", "0.1.0": "### Added\n\n- First."} {
		if got, ok := Notes(changelog, version); !ok || got != want {
			t.Errorf("%s: %q, want %q", version, got, want)
		}
	}
	if _, ok := Notes(changelog, "0.3.0"); ok {
		t.Error("a version without a section was found")
	}
	if checkNotes([]byte("## 1.0.0\n"), "1.0.0") == nil {
		t.Error("an empty section passed")
	}
}
