package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// smidjaPath finds smidja, smidja explorer's command line: $SMIDJA, else
// smidja on PATH, else the one built in ../smidja-explorer/bin beside this
// repository.
func (r repo) smidjaPath() (string, error) {
	if p := os.Getenv("SMIDJA"); p != "" {
		return p, nil
	}
	if p, err := exec.LookPath("smidja"); err == nil {
		return p, nil
	}
	if p, err := exec.LookPath(filepath.Join(filepath.Dir(r.root), "smidja-explorer", "bin", "smidja")); err == nil {
		return p, nil
	}
	return "", errors.New("smidja not found: set SMIDJA, put smidja on PATH, or build smidja explorer beside this repository (wails3 build)")
}

type checkFlags struct {
	live         bool
	address, key string
}

func (r repo) checkCommand(args []string) error {
	var f checkFlags
	ids, err := flags("check", args, func(fs *flag.FlagSet) {
		fs.BoolVar(&f.live, "live", false, "build and start each Go extension, and run the conformance check against it")
		fs.StringVar(&f.address, "address", "", "the address of one tool run by hand")
		fs.StringVar(&f.key, "key", "", "its key, with -address")
	})
	if err != nil {
		return err
	}
	if f.address != "" && len(ids) != 1 {
		return errors.New("-address checks one extension: name its id")
	}
	return r.check(ids, f)
}

// check runs smidja extension check on each folder, with its tool's address
// when there is one, all of them even when one fails.
func (r repo) check(ids []string, f checkFlags) error {
	smidja, err := r.smidjaPath()
	if err != nil {
		return err
	}
	exts, err := r.extensions(ids)
	if err != nil {
		return err
	}
	failed := 0
	for _, e := range exts {
		fmt.Printf("== check: %s\n", e.ID)
		if err := r.checkOne(smidja, e, f); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", e.ID, err)
			failed++
		}
	}
	if failed > 0 {
		return errFailed
	}
	return nil
}

func (r repo) checkOne(smidja string, e extension, f checkFlags) error {
	switch {
	case f.address != "":
		return command(r.root, smidja, "extension", "check", e.Dir, "--address", f.address, "--key", f.key)
	case f.live && e.isGo():
		return r.checkLive(smidja, e)
	case f.live:
		fmt.Printf("%s is not a Go module: its folder is checked; start it by hand and give -address for the rest\n", e.ID)
	}
	return command(r.root, smidja, "extension", "check", e.Dir)
}

func (r repo) packCommand(args []string) error {
	var key string
	ids, err := flags("pack", args, func(fs *flag.FlagSet) {
		fs.StringVar(&key, "key", os.Getenv("SMIDJA_SIGNING_KEY"), "the signing key file, outside the repository")
	})
	if err != nil {
		return err
	}
	smidja, err := r.smidjaPath()
	if err != nil {
		return err
	}
	exts, err := r.extensions(ids)
	if err != nil {
		return err
	}
	if key == "" {
		fmt.Println("no key (-key or SMIDJA_SIGNING_KEY): the packages are not signed")
	}
	for _, e := range exts {
		if err := r.pack(smidja, e, key); err != nil {
			return fmt.Errorf("%s: %w", e.ID, err)
		}
	}
	return nil
}

// pack writes dist/<id>-<version>.smidja-extension; smidja refuses to write
// over one there already.
func (r repo) pack(smidja string, e extension, key string) error {
	dist := filepath.Join(r.root, "dist")
	if err := os.MkdirAll(dist, 0o755); err != nil {
		return err
	}
	fmt.Printf("== pack: %s\n", e.ID)
	return command(r.root, smidja, packArgs(e, dist, key)...)
}

// packArgs are smidja's arguments packing e into dir as
// <id>-<version>.smidja-extension, signed when key is a key file.
func packArgs(e extension, dir, key string) []string {
	args := []string{"extension", "pack", e.Dir, "--out", filepath.Join(dir, e.packageName())}
	if key != "" {
		args = append(args, "--key", key)
	}
	return args
}

// packageName is the file name of e's package.
func (e extension) packageName() string {
	return e.ID + "-" + e.Manifest.Version + ".smidja-extension"
}
