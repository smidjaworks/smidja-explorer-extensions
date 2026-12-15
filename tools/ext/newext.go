package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// templateID is the id the template's files say, replaced by the new one.
const templateID = "go-docker-template"

// validID is an extension's id, as the schema has it.
var validID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)

func (r repo) newCommand(args []string) error {
	if len(args) != 1 {
		return errors.New("new takes the new extension's id")
	}
	id := args[0]
	if !validID.MatchString(id) {
		return fmt.Errorf("%q is not an id: a lower-case letter, then letters, digits and -, at most 40", id)
	}
	dst := filepath.Join(r.root, "extensions", id)
	if _, err := os.Stat(dst); err == nil {
		return fmt.Errorf("extensions/%s is there already", id)
	}
	if err := copyTemplate(filepath.Join(r.root, "templates", "go-docker"), dst, id); err != nil {
		return err
	}
	if err := command(r.root, "go", "work", "use", "./extensions/"+id); err != nil {
		return err
	}
	fmt.Printf("extensions/%s made; next: its manifest, locales, hooks, icon, README, DEVELOPMENT.md and CHANGELOG, and a row in the root README\n", id)
	return nil
}

// copyTemplate copies the template's files to dst, with id in place of
// the template's id in their paths and their text.
func copyTemplate(src, dst, id string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, strings.ReplaceAll(rel, templateID, id))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, []byte(strings.ReplaceAll(string(raw), templateID, id)), 0o644)
	})
}
