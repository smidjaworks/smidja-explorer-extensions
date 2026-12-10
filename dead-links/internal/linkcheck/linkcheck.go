// Package linkcheck asks web addresses whether they are still there: a HEAD
// request (a GET of one byte when HEAD is refused), a few at a time and at
// most a few per host, with a timeout per address and a few redirects
// followed. An address is dead on 404, 410, a name that does not resolve or
// a refused connection; a 5xx, a timeout or any other failure is "could not
// check", never dead.
//
// linkcheck.go is the checker and its options; classify.go the verdicts;
// pool.go running many addresses at once; cache.go the answers kept for a
// while; refused_*.go the refused connection by system.
package linkcheck

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Options tune a Checker; zero values take the defaults.
type Options struct {
	Workers      int           // addresses asked at once; default 4
	PerHost      int           // of them at most on one host; default 2
	Timeout      time.Duration // per address, redirects included; default 10 s
	MaxRedirects int           // default 5
	UserAgent    string
	CacheFor     time.Duration // how long an answer is kept; default 15 min
	Transport    http.RoundTripper
}

// Checker checks addresses.
type Checker struct {
	opt    Options
	client *http.Client
	hosts  *hostLimits
	cache  *cache
}

// New makes a Checker.
func New(opt Options) *Checker {
	opt = withDefaults(opt)
	c := &Checker{opt: opt, hosts: newHostLimits(opt.PerHost), cache: newCache(opt.CacheFor)}
	c.client = &http.Client{Transport: opt.Transport, CheckRedirect: c.checkRedirect}
	return c
}

func withDefaults(o Options) Options {
	if o.Workers <= 0 {
		o.Workers = 4
	}
	if o.PerHost <= 0 {
		o.PerHost = 2
	}
	if o.Timeout <= 0 {
		o.Timeout = 10 * time.Second
	}
	if o.MaxRedirects <= 0 {
		o.MaxRedirects = 5
	}
	if o.CacheFor <= 0 {
		o.CacheFor = 15 * time.Minute
	}
	if o.UserAgent == "" {
		o.UserAgent = "smidja-dead-links/0.1"
	}
	return o
}

var errTooManyRedirects = errors.New("too many redirects")

func (c *Checker) checkRedirect(_ *http.Request, via []*http.Request) error {
	if len(via) > c.opt.MaxRedirects {
		return errTooManyRedirects
	}
	return nil
}

// Check asks one address, or answers from the cache.
func (c *Checker) Check(ctx context.Context, address string) Result {
	if r, ok := c.cache.get(address); ok {
		return r
	}
	r := c.probe(ctx, address)
	c.cache.put(r)
	return r
}

func (c *Checker) probe(ctx context.Context, address string) Result {
	ctx, cancel := context.WithTimeout(ctx, c.opt.Timeout)
	defer cancel()
	status, err := c.ask(ctx, http.MethodHead, address)
	if err == nil && headRefused(status) {
		status, err = c.ask(ctx, http.MethodGet, address)
	}
	if err != nil {
		return fromError(address, err)
	}
	return fromStatus(address, status)
}

// headRefused is a status that may mean the site does not answer HEAD.
func headRefused(status int) bool {
	switch status {
	case http.StatusForbidden, http.StatusMethodNotAllowed, http.StatusNotImplemented, http.StatusBadRequest:
		return true
	}
	return false
}

func (c *Checker) ask(ctx context.Context, method, address string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, method, address, http.NoBody)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", errBadAddress, err)
	}
	req.Header.Set("User-Agent", c.opt.UserAgent)
	if method == http.MethodGet {
		req.Header.Set("Range", "bytes=0-0")
	}
	res, err := c.client.Do(req)
	if err != nil {
		return 0, err
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 64<<10))
	_ = res.Body.Close()
	return res.StatusCode, nil
}
