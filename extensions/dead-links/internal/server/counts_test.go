package server

import (
	"slices"
	"testing"

	"smidja.app/extensions/dead-links/internal/linkcheck"
	"smidja.app/extensions/kit/protocol"
)

// An address of several files is one link checked and one dead, however
// many files and batches it is met in.
func TestAnAddressCountsOnce(t *testing.T) {
	const post = "https://x.example/post"
	found := func(refs ...int64) outcome {
		var files []protocol.GivenFile
		for _, r := range refs {
			files = append(files, protocol.GivenFile{Ref: r, Sources: &protocol.Sources{Origin: post}})
		}
		return outcomeOf(collect(files), []linkcheck.Result{{URL: post, Verdict: linkcheck.Dead}})
	}
	runs := newRuns()
	runs.add(&protocol.Batch{Run: "r", Index: 1, Count: 2}, found(1, 2, 3))
	total, _ := runs.add(&protocol.Batch{Run: "r", Index: 2, Count: 2}, found(4, 5))
	if len(total.verdicts) != 1 || total.count(linkcheck.Dead) != 1 || total.rows != 5 || len(total.deadRefs) != 5 {
		t.Errorf("%d links, %d dead, %d rows, %d files; want 1, 1, 5, 5", len(total.verdicts), total.count(linkcheck.Dead), total.rows, len(total.deadRefs))
	}
}

// Tag them on some of a run's files leaves the run's own list as it was.
func TestRunRefsAreACopy(t *testing.T) {
	runs := newRuns()
	runs.add(&protocol.Batch{Run: "r", Index: 1, Count: 1}, outcome{deadRefs: []int64{1, 2, 3, 4}})
	got, _ := runs.refs("r")
	_ = slices.DeleteFunc(got, func(r int64) bool { return r < 3 })
	if kept, _ := runs.refs("r"); !slices.Equal(kept, []int64{1, 2, 3, 4}) {
		t.Errorf("the run keeps %v, want 1 to 4", kept)
	}
}
