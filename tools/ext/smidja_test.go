package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// program writes a file the system takes for a program and returns its path.
func program(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if runtime.GOOS == "windows" {
		path += ".exe"
	}
	write(t, path, "")
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestSmidjaPath goes through the places in order, the command line's old
// name, rl, lying in each of them and never taken.
func TestSmidjaPath(t *testing.T) {
	beside, onPath := t.TempDir(), t.TempDir()
	r := repo{root: filepath.Join(beside, "smidja-explorer-extensions")}
	bin := filepath.Join(beside, "smidja-explorer", "bin")
	t.Setenv("RL", program(t, t.TempDir(), "rl"))
	program(t, onPath, "rl")
	program(t, bin, "rl")
	t.Setenv("PATH", onPath)
	t.Setenv("SMIDJA", "")

	if p, err := r.smidjaPath(); err == nil || !strings.Contains(err.Error(), "set SMIDJA") {
		t.Errorf("with rl alone: %q, %v", p, err)
	}
	expect := func(where, want string) {
		t.Helper()
		if p, err := r.smidjaPath(); err != nil || !strings.EqualFold(p, want) {
			t.Errorf("%s: %q, %v, want %q", where, p, err, want)
		}
	}
	expect("beside the repository", program(t, bin, "smidja"))
	expect("on PATH", program(t, onPath, "smidja"))
	set := filepath.Join(beside, "elsewhere", "smidja")
	t.Setenv("SMIDJA", set)
	expect("$SMIDJA", set)
}
