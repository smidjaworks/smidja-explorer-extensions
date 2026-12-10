package linkcheck

import (
	"sync"
	"time"
)

// maxCached bounds the cache; past it, it starts empty again.
const maxCached = 50000

// cache keeps the alive and dead answers for a while, so the app's next
// call for the rest of a folder does not ask an address twice. "Could not
// check" is not kept: it may be different a minute later.
type cache struct {
	mu   sync.Mutex
	For  time.Duration
	now  func() time.Time
	byID map[string]cached
}

type cached struct {
	r  Result
	at time.Time
}

func newCache(d time.Duration) *cache {
	return &cache{For: d, now: time.Now, byID: map[string]cached{}}
}

func (c *cache) get(address string) (Result, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.byID[address]
	if !ok || c.now().Sub(e.at) > c.For {
		return Result{}, false
	}
	return e.r, true
}

func (c *cache) put(r Result) {
	if r.Verdict == Unknown {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.byID) >= maxCached {
		c.byID = map[string]cached{}
	}
	c.byID[r.URL] = cached{r: r, at: c.now()}
}
