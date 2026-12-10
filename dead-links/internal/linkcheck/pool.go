package linkcheck

import (
	"context"
	"net/url"
	"strings"
	"sync"
)

// CheckAll checks every address, Workers at a time and PerHost at most on
// one host, and calls done after each with how many are finished. The
// results are in the order of addresses. When ctx ends, the addresses not
// yet asked are Unknown with ReasonTimeout.
func (c *Checker) CheckAll(ctx context.Context, addresses []string, done func(n int)) []Result {
	results := make([]Result, len(addresses))
	jobs := make(chan int)
	var wg sync.WaitGroup
	var mu sync.Mutex
	finished := 0
	for range c.opt.Workers {
		wg.Go(func() {
			for i := range jobs {
				results[i] = c.checkLimited(ctx, addresses[i])
				mu.Lock()
				finished++
				if done != nil {
					done(finished)
				}
				mu.Unlock()
			}
		})
	}
	for i := range addresses {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return results
}

func (c *Checker) checkLimited(ctx context.Context, address string) Result {
	host := hostOf(address)
	if !c.hosts.take(ctx, host) {
		return Result{URL: address, Verdict: Unknown, Reason: ReasonTimeout}
	}
	defer c.hosts.give(host)
	if ctx.Err() != nil {
		return Result{URL: address, Verdict: Unknown, Reason: ReasonTimeout}
	}
	return c.Check(ctx, address)
}

func hostOf(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

// hostLimits caps the requests at once per host.
type hostLimits struct {
	mu    sync.Mutex
	per   int
	slots map[string]chan struct{}
}

func newHostLimits(per int) *hostLimits {
	return &hostLimits{per: per, slots: map[string]chan struct{}{}}
}

func (h *hostLimits) slot(host string) chan struct{} {
	h.mu.Lock()
	defer h.mu.Unlock()
	s, ok := h.slots[host]
	if !ok {
		s = make(chan struct{}, h.per)
		h.slots[host] = s
	}
	return s
}

func (h *hostLimits) take(ctx context.Context, host string) bool {
	select {
	case h.slot(host) <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}

func (h *hostLimits) give(host string) { <-h.slot(host) }
