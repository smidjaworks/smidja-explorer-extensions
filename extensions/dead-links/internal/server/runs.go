package server

import (
	"maps"
	"slices"
	"sync"
	"time"

	"smidja.app/extensions/dead-links/internal/linkcheck"
	"smidja.app/extensions/kit/protocol"
)

// runForget is how long a run's totals are kept after its last batch was
// seen, or after it ended, for the dialog's Tag them.
const runForget = time.Hour

// runs keeps a folder command's totals across its batches, by the app's
// run id, so the last batch's toast or dialog speaks for the whole folder.
// A tool restarted between two batches starts the totals again.
type runs struct {
	mu   sync.Mutex
	open map[string]*runTotal
	done map[string]*runTotal // ended runs, for the dialog's Tag them
}

type runTotal struct {
	o    outcome
	refs map[int64]bool
	seen time.Time
}

func newRuns() *runs {
	return &runs{open: map[string]*runTotal{}, done: map[string]*runTotal{}}
}

// add adds one call's outcome to its run. It answers the run's total and
// true on the last batch, and o and false before it. A call with no batch
// is a run of its own.
func (r *runs) add(b *protocol.Batch, o outcome) (outcome, bool) {
	if b == nil || b.Run == "" {
		return o, b.Last()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.forget(time.Now())
	t := r.open[b.Run]
	if t == nil {
		t = &runTotal{o: outcome{verdicts: map[string]linkcheck.Verdict{}}, refs: map[int64]bool{}}
		r.open[b.Run] = t
	}
	t.merge(o)
	t.seen = time.Now()
	if !b.Last() {
		return o, false
	}
	delete(r.open, b.Run)
	r.done[b.Run] = t
	return t.o, true
}

// refs answers the dead files of an ended run, the caller's to change.
func (r *runs) refs(run string) ([]int64, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.done[run]
	if !ok {
		return nil, false
	}
	return slices.Clone(t.o.deadRefs), true
}

func (r *runs) forget(now time.Time) {
	for _, m := range []map[string]*runTotal{r.open, r.done} {
		for id, t := range m {
			if now.Sub(t.seen) > runForget {
				delete(m, id)
			}
		}
	}
}

// merge adds a batch's outcome, keeping at most listMax dead links to list.
// An address met in two batches counts once, as it answered last.
func (t *runTotal) merge(o outcome) {
	maps.Copy(t.o.verdicts, o.verdicts)
	t.o.rows += o.rows
	t.o.dead = append(t.o.dead, o.dead[:min(len(o.dead), listMax-len(t.o.dead))]...)
	for _, ref := range o.deadRefs {
		if !t.refs[ref] {
			t.refs[ref] = true
			t.o.deadRefs = append(t.o.deadRefs, ref)
		}
	}
}
