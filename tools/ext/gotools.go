package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// goTool runs test, vet, lint or fmt in each module, all of them even when one
// fails.
func (r repo) goTool(cmd string, ids []string) error {
	dirs, err := r.modules(ids)
	if err != nil {
		return err
	}
	failed := 0
	for _, dir := range dirs {
		fmt.Printf("== %s: %s\n", cmd, r.rel(dir))
		if err := runIn(dir, cmd); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", r.rel(dir), err)
			failed++
		}
	}
	if failed > 0 {
		fmt.Fprintf(os.Stderr, "%s failed in %d of %d modules\n", cmd, failed, len(dirs))
		return errFailed
	}
	return nil
}

func runIn(dir, cmd string) error {
	switch cmd {
	case "test":
		return command(dir, "go", "test", "./...")
	case "lint":
		return command(dir, "golangci-lint", "run", "./...")
	case "fmt":
		return command(dir, "golangci-lint", "fmt", "./...")
	}
	if err := gofmtClean(dir); err != nil {
		return err
	}
	return command(dir, "go", "vet", "./...")
}

func gofmtClean(dir string) error {
	c := exec.Command("gofmt", "-l", ".")
	c.Dir = dir
	var out bytes.Buffer
	c.Stdout, c.Stderr = &out, os.Stderr
	if err := c.Run(); err != nil {
		return err
	}
	if files := strings.TrimSpace(out.String()); files != "" {
		return fmt.Errorf("not gofmt'ed:\n%s", files)
	}
	return nil
}

// command runs name with args in dir, its output to this one's.
func command(dir, name string, args ...string) error {
	c := exec.Command(name, args...)
	c.Dir = dir
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	return c.Run()
}
