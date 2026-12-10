package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// pages commits dist/site, as publish wrote it, as the whole of the local
// branch gh-pages, which GitHub Pages serves; it never pushes. The branch is
// worked on in a temporary worktree, so the checkout stays as it is.

// pagesBranch is the branch GitHub Pages serves.
const pagesBranch = "gh-pages"

func (r repo) pagesCommand(args []string) error {
	if len(args) > 0 {
		return errors.New("pages takes nothing: it commits dist/site")
	}
	site := filepath.Join(r.root, "dist", "site")
	if _, err := os.Stat(filepath.Join(site, "v1", "products", product, "catalog.json")); err != nil {
		return errors.New("dist/site holds no source: run publish first")
	}
	tmp, err := os.MkdirTemp("", "ext-pages-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	wt := filepath.Join(tmp, pagesBranch)
	if err := r.pagesWorktree(wt); err != nil {
		return err
	}
	defer func() { _ = command(r.root, "git", "worktree", "remove", "--force", wt) }()
	changed, err := commitSite(site, wt)
	if err != nil || !changed {
		return err
	}
	fmt.Printf("== %s holds the source; publish it with: git push origin %s\n", pagesBranch, pagesBranch)
	return nil
}

// pagesWorktree checks gh-pages out at wt, made as an empty branch of its
// own history the first time.
func (r repo) pagesWorktree(wt string) error {
	if exec.Command("git", "-C", r.root, "rev-parse", "--verify", "--quiet", "refs/heads/"+pagesBranch).Run() == nil {
		return command(r.root, "git", "worktree", "add", wt, pagesBranch)
	}
	if err := command(r.root, "git", "worktree", "add", "--detach", wt); err != nil {
		return err
	}
	return command(wt, "git", "checkout", "--orphan", pagesBranch)
}

// commitSite replaces wt's files by site's and commits them; changed is
// false when the site is what the branch holds already.
func commitSite(site, wt string) (changed bool, err error) {
	if err := command(wt, "git", "rm", "-rfq", "--ignore-unmatch", "."); err != nil {
		return false, err
	}
	if err := copyTree(site, wt); err != nil {
		return false, err
	}
	// Bytes as they are: the documents are signed, so git converts nothing.
	if err := os.WriteFile(filepath.Join(wt, ".gitattributes"), []byte("* -text\n"), 0o644); err != nil {
		return false, err
	}
	if err := command(wt, "git", "add", "-A"); err != nil {
		return false, err
	}
	status, err := exec.Command("git", "-C", wt, "status", "--porcelain").Output()
	if err != nil {
		return false, err
	}
	if strings.TrimSpace(string(status)) == "" {
		fmt.Printf("== %s holds this source already\n", pagesBranch)
		return false, nil
	}
	return true, command(wt, "git", "commit", "-q", "-m", "Publish the static source")
}

// copyTree copies src's files into dst.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, 0o644)
	})
}
