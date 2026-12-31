package outcomes

import (
	"fmt"
	"hash"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/s0enke/todd/internal/savedby"
	"github.com/s0enke/todd/internal/vcs"
)

// Check is the outcome cache of one check: the store and the inputs all
// its runs share. A nil Check keeps nothing and finds nothing.
type Check struct {
	store   *Store
	base    Run
	mu      sync.Mutex
	trees   map[string]hash.Cloner // the key's tree part by files set (#1591)
	hashed  int                    // the tree parts hashed
	lookups int                    // the Gets and Reports
	took    time.Duration          // their total time
	clock   func() time.Time       // time.Now when nil
	origin  *Check                 // the check Production derived this one from, which counts its lookups
}

// Lookups is the count of the check's store lookups (Get, Report) and their
// total time (#1591), those of the checks Production derives from it
// included.
func (c *Check) Lookups() (int, time.Duration) {
	if c == nil {
		return 0, 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lookups, c.took
}

// counter is the check that counts c's lookups: its origin, else c.
func (c *Check) counter() *Check {
	if c.origin != nil {
		return c.origin
	}
	return c
}

// now is the check's clock.
func (c *Check) now() time.Time {
	if c.clock == nil {
		return time.Now()
	}
	return c.clock()
}

// looked counts a lookup that started at start, on c's counter.
func (c *Check) looked(start time.Time) {
	end := c.now()
	o := c.counter()
	o.mu.Lock()
	o.lookups++
	o.took += end.Sub(start)
	o.mu.Unlock()
}

// Fingerprinted runs the adapter's toolchain fingerprint with run: its
// stdout, and whether it ran: not without a Fingerprinter, or when it
// fails (#967).
func Fingerprinted(adapter any, run func(argv []string) (stdout []byte, exit int, timedOut bool, err error)) ([]byte, bool) {
	f, ok := adapter.(Fingerprinter)
	if !ok {
		return nil, false
	}
	fingerprint, exit, timedOut, err := run(f.Fingerprint())
	return fingerprint, err == nil && exit == 0 && !timedOut
}

// StartWith opens the store in Dir(cache) for a check: base holds the
// project root, the exec prefix and the env; StartWith adds the root's
// tree (Scan: without .git and the files .toddignore excludes, which vcs
// matches), and the adapter's toolchain fingerprint, already
// run: its stdout, and whether the run succeeded (#967). nil, so the check
// runs uncached, when it didn't or the tree can't be read.
func StartWith(vcs vcs.VCS, cache string, base Run, fingerprint []byte, ran bool) *Check {
	tree, scanErr := Scan(vcs, base.Root)
	dir, dirErr := Dir(cache)
	if !ran || scanErr != nil || dirErr != nil {
		return nil
	}
	base.Tree, base.Fingerprint = tree, string(fingerprint)
	return &Check{store: Open(dir).of(base.Root), base: base}
}

// key is the key of the check's run with files set and command. The tree
// part is hashed once for each files set (#1591): a lookup then hashes
// only its command.
func (c *Check) key(files map[string]string, command Command) [32]byte {
	set := filesSet(files)
	c.mu.Lock()
	state, ok := c.trees[set]
	if !ok {
		r := c.base
		r.Files = files
		state = r.treeState()
		if c.trees == nil {
			c.trees = map[string]hash.Cloner{}
		}
		c.trees[set] = state
		c.hashed++
	}
	c.mu.Unlock()
	return commandKey(state, command)
}

// filesSet names a files set by each path and its content's hash.
func filesSet(files map[string]string) string {
	var b strings.Builder
	for _, f := range slices.Sorted(maps.Keys(files)) {
		_, _ = fmt.Fprintf(&b, "%d:%s\n%s\n", len(f), f, sum([]byte(files[f]))) // a Builder write never fails
	}
	return b.String()
}

// Get is the stored outcome of the run with files set and command.
func (c *Check) Get(files map[string]string, command Command) (Outcome, bool) {
	if c == nil {
		return Outcome{}, false
	}
	defer c.looked(c.now())
	return c.store.Get(c.key(files, command))
}

// Report is the stored report of the mutation-tool call with files set and
// command (#350).
func (c *Check) Report(files map[string]string, command Command) ([]byte, bool) {
	if c == nil {
		return nil, false
	}
	defer c.looked(c.now())
	return c.store.Report(c.key(files, command))
}

// GetFrom is Get, and whose the outcome is (#2084).
func (c *Check) GetFrom(files map[string]string, command Command) (Outcome, savedby.Clone, bool) {
	if c == nil {
		return Outcome{}, savedby.Unknown, false
	}
	defer c.looked(c.now())
	return c.store.getFrom(c.key(files, command))
}

// ReportFrom is Report, and whose the report is (#2084).
func (c *Check) ReportFrom(files map[string]string, command Command) ([]byte, savedby.Clone, bool) {
	report, ok := c.Report(files, command)
	if !ok {
		return nil, savedby.Unknown, false
	}
	return report, c.store.reportOf(c.key(files, command)), true
}

// PutReport stores report for the mutation-tool call with files set and
// command.
func (c *Check) PutReport(files map[string]string, command Command, report []byte) {
	if c != nil {
		c.store.PutReport(c.key(files, command), report)
	}
}

// Put stores o for the run with files set and command, unless it is a
// timeout or no result (Store.Put).
func (c *Check) Put(files map[string]string, command Command, o Outcome) {
	if c != nil {
		c.store.Put(c.key(files, command), o)
	}
}
