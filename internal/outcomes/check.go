package outcomes

import (
	"github.com/s0enke/todd/internal/toddignore"
	"github.com/s0enke/todd/internal/vcs"
)

// Check is the outcome cache of one check: the store and the inputs all
// its runs share. A nil Check keeps nothing and finds nothing.
type Check struct {
	store *Store
	base  Run
}

// Start opens the store in Dir(cache) for a check: base holds the project
// root, the exec prefix and the env; Start adds the root's tree and the
// adapter's toolchain fingerprint, which run runs. nil, so the check runs
// uncached, when the adapter has no fingerprint, it fails or the tree
// can't be read.
func Start(cache string, adapter any, base Run, run func(argv []string) (stdout []byte, exit int, timedOut bool, err error)) *Check {
	fingerprint, ran := Fingerprinted(adapter, run)
	return StartWith(toddignore.VCS, cache, base, fingerprint, ran)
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

// StartWith is Start with the fingerprint already run: its stdout, and
// whether the run succeeded (#967). nil when it didn't or the tree can't
// be read.
func StartWith(vcs vcs.VCS, cache string, base Run, fingerprint []byte, ran bool) *Check {
	tree, scanErr := Scan(vcs, base.Root)
	dir, dirErr := Dir(cache)
	if !ran || scanErr != nil || dirErr != nil {
		return nil
	}
	base.Tree, base.Fingerprint = tree, string(fingerprint)
	return &Check{Open(dir), base}
}

// key is the key of the check's run with files set and command.
func (c *Check) key(files map[string]string, command Command) [32]byte {
	r := c.base
	r.Files, r.Command = files, command
	return r.Key()
}

// Get is the stored outcome of the run with files set and command.
func (c *Check) Get(files map[string]string, command Command) (Outcome, bool) {
	if c == nil {
		return Outcome{}, false
	}
	return c.store.Get(c.key(files, command))
}

// Report is the stored report of the mutation-tool call with files set and
// command (#350).
func (c *Check) Report(files map[string]string, command Command) ([]byte, bool) {
	if c == nil {
		return nil, false
	}
	return c.store.Report(c.key(files, command))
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
