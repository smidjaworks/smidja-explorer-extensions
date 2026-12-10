package main

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"path/filepath"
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
