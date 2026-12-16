package mutation

import (
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// timing is a preparing whose Times reads the preamble's file as the timed
// run in seconds. It records the limit of each run Planned plans.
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
