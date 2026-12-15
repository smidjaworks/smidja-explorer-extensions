package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// verify serves site at the source's path on loopback and reads it back
// with mkt catalog -static, as smidja explorer reads a static source: the
// catalogue and every index, their signatures by pub, their expiry, no
// level above Signed.
func (p publishing) verify(site, pub string) error {
	address, stop, err := serveSite(site, p.base)
	if err != nil {
		return err
	}
	defer stop()
	fmt.Println("== read back")
	return p.mkt.call(p.run, p.r.root, "catalog", "-server", address, "-product", product, "-key", pub, "-static")
}

// serveSite serves dir at base on a free loopback port; stop ends it.
func serveSite(dir, base string) (address string, stop func(), err error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	mux := http.NewServeMux()
	mux.Handle(base+"/", http.StripPrefix(base, http.FileServer(http.Dir(dir))))
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = srv.Serve(l) }()
	return "http://" + l.Addr().String() + base, func() { _ = srv.Close() }, nil
}

// release is one version of an item, as the index names it.
type release struct{ Name, Version string }

// checkListed refuses a source whose index lacks a release just packed and
// not revoked: marketplace static leaves out one whose image it cannot
// reach and still succeeds, and the app would then lose the extension.
func checkListed(site string, packed []releaseChecks) error {
	raw, err := os.ReadFile(indexFile(site))
	if err != nil {
		return err
	}
	var index struct {
		Items []struct {
			Name     string
			Versions []struct{ Version string }
		}
		Revoked struct{ Versions []release }
	}
	if err := json.Unmarshal(raw, &index); err != nil {
		return fmt.Errorf("the index: %w", err)
	}
	known := index.Revoked.Versions
	for _, it := range index.Items {
		for _, v := range it.Versions {
			known = append(known, release{it.Name, v.Version})
		}
	}
	var errs []error
	for _, c := range packed {
		if !slices.Contains(known, release{c.Name, c.Version}) {
			errs = append(errs, fmt.Errorf("%s %s is not in the catalogue: is its image pushed, public and reachable? (docs/publishing.md, The images)", c.Name, c.Version))
		}
	}
	return errors.Join(errs...)
}

// indexFile is the source's index of extensions.
func indexFile(site string) string {
	return filepath.Join(site, "v1", "products", product, "kinds", "extension", "index.json")
}

// checkSizes refuses a file of dir larger than limit bytes: GitHub Pages
// does not serve it (a larger package goes in a release instead).
func checkSizes(dir string, limit int64) error {
	var errs []error
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Size() > limit {
			errs = append(errs, fmt.Errorf("%s: %d bytes, more than the %d GitHub Pages serves", path, info.Size(), limit))
		}
		return nil
	})
	return errors.Join(err, errors.Join(errs...))
}
