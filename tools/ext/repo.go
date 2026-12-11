package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// repo is the repository: its root, the folder with go.work.
type repo struct{ root string }

// extension is one folder of extensions/: its id and its manifest's parts
// these commands read.
type extension struct {
	ID       string
	Dir      string
	Manifest struct {
		ID        string `json:"id"`
		Version   string `json:"version"`
		Name      string `json:"name"`
		Publisher struct {
			ID string `json:"id"`
		} `json:"publisher"`
		Run struct {
			Runtime string `json:"runtime"`
			Image   string `json:"image"`
		} `json:"run"`
	}
}

func findRepo() (repo, error) {
	dir, err := os.Getwd()
	if err != nil {
		return repo{}, err
	}
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "go.work")); err == nil {
			return repo{root: d}, nil
		}
		if filepath.Dir(d) == d {
			return repo{}, errors.New("not inside the extensions repository (no go.work above)")
		}
	}
}

// extensions are the extensions named by ids, every one when ids is empty,
// sorted by id.
func (r repo) extensions(ids []string) ([]extension, error) {
	dirs, err := filepath.Glob(filepath.Join(r.root, "extensions", "*", "extension.json"))
	if err != nil {
		return nil, err
	}
	var all []extension
	for _, path := range dirs {
		e, err := readExtension(filepath.Dir(path))
		if err != nil {
			return nil, err
		}
		all = append(all, e)
	}
	return pick(all, ids)
}

func pick(all []extension, ids []string) ([]extension, error) {
	if len(ids) == 0 {
		return all, nil
	}
	var out []extension
	for _, id := range ids {
		i := slices.IndexFunc(all, func(e extension) bool { return e.ID == id })
		if i < 0 {
			return nil, fmt.Errorf("no extension %q in extensions/", id)
		}
		out = append(out, all[i])
	}
	return out, nil
}

func readExtension(dir string) (extension, error) {
	e := extension{ID: filepath.Base(dir), Dir: dir}
	raw, err := os.ReadFile(filepath.Join(dir, "extension.json"))
	if err == nil {
		err = json.Unmarshal(raw, &e.Manifest)
	}
	if err != nil {
		return e, fmt.Errorf("%s: %w", filepath.Join(dir, "extension.json"), err)
	}
	if e.Manifest.ID != e.ID {
		return e, fmt.Errorf("extensions/%s holds the extension %q; a folder is named by its id", e.ID, e.Manifest.ID)
	}
	return e, nil
}

// name is the extension's English name, its %key% looked up.
func (e extension) name() string {
	key, ok := strings.CutPrefix(e.Manifest.Name, "%")
	if !ok {
		return e.Manifest.Name
	}
	words := map[string]string{}
	raw, _ := os.ReadFile(filepath.Join(e.Dir, "locales", "en.json"))
	_ = json.Unmarshal(raw, &words)
	return words[strings.TrimSuffix(key, "%")]
}

// isGo says whether the extension is a Go module.
func (e extension) isGo() bool {
	_, err := os.Stat(filepath.Join(e.Dir, "go.mod"))
	return err == nil
}

// modules are the Go modules to work on: those of the ids' extensions, or
// with no ids every module of go.work.
func (r repo) modules(ids []string) ([]string, error) {
	if len(ids) == 0 {
		return r.workModules()
	}
	exts, err := r.extensions(ids)
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, e := range exts {
		if e.isGo() {
			dirs = append(dirs, e.Dir)
		}
	}
	return dirs, nil
}

func (r repo) workModules() ([]string, error) {
	c := exec.Command("go", "work", "edit", "-json")
	c.Dir = r.root
	out, err := c.Output()
	if err != nil {
		return nil, fmt.Errorf("go work edit -json: %w", err)
	}
	var work struct{ Use []struct{ DiskPath string } }
	if err := json.Unmarshal(out, &work); err != nil {
		return nil, err
	}
	dirs := make([]string, 0, len(work.Use))
	for _, u := range work.Use {
		dirs = append(dirs, filepath.Join(r.root, filepath.FromSlash(u.DiskPath)))
	}
	return dirs, nil
}

func (r repo) list() error {
	exts, err := r.extensions(nil)
	if err != nil {
		return err
	}
	for _, e := range exts {
		fmt.Printf("%-20s %-8s %-8s %s\n", e.ID, e.Manifest.Version, e.Manifest.Run.Runtime, e.name())
	}
	return nil
}

// rel is path relative to the root, for messages.
func (r repo) rel(path string) string {
	if rel, err := filepath.Rel(r.root, path); err == nil {
		return filepath.ToSlash(rel)
	}
	return path
}
