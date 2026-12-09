package mutation

import (
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// timing is a preparing that is also a lang.Timer: its preamble's file pre
// holds the timed run in seconds. It records the limit of each run Planned
// plans.
type timing struct {
	preparing
	mu     *sync.Mutex
	limits *[]time.Duration
}

func (timing) Times(b []byte) (time.Duration, time.Duration, error) {
	s, err := strconv.Atoi(strings.TrimSpace(string(b)))
	return time.Duration(s) * time.Second, 0, err
}

func (t timing) Planned(argv []string, run lang.MutationRun) []string {
	t.mu.Lock()
	*t.limits = append(*t.limits, run.Limit)
	t.mu.Unlock()
	return t.preparing.Planned(argv, run)
}

func newTiming(t *testing.T, limits *[]time.Duration) timing {
	dir := t.TempDir()
	return timing{preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}, &sync.Mutex{}, limits}
}

// Core computes a prepared run's limit (#1136): Q84's rule of the timed run
// the adapter reads from the preamble, 7 s -> 2*7+10 = 24 s, for each shard
// and each rerun alone.
func TestSetGivesThePreparedLimit(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var limits []time.Duration
	l := newTiming(t, &limits)
	c := runner.Config{MutationTimeout: time.Minute}

	if _, problem := Set(l, funcsRun{runs: filepath.Join(t.TempDir(), "runs")}, c, parseStatus("e"), root, ".", nil, []string{"A", "U"}); problem != "" {
		t.Fatal(problem)
	}

	if len(limits) < 2 {
		t.Fatalf("planned runs %v; want a shard's and U's rerun", limits)
	}
	for _, got := range limits {
		if got != 24*time.Second {
			t.Errorf("planned limits %v; want 24s each", limits)
			break
		}
	}
}

// A run without a preamble gets no limit from core (#1136): the adapter keeps
// its own.
func TestPlannedWithoutPreambleGivesNoLimit(t *testing.T) {
	var limits []time.Duration
	l := newTiming(t, &limits)

	planned(l, []string{"run"}, lang.MutationRun{Mutant: "m1"})

	if len(limits) != 1 || limits[0] != 0 {
		t.Errorf("planned limits %v; want one run with none", limits)
	}
}
