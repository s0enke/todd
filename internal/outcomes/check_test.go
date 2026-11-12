package outcomes_test

import (
	"bytes"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
)

// adapter is a language adapter with a toolchain fingerprint.
type adapter struct{}

func (adapter) Fingerprint() []string { return []string{"toolchain"} }

// toolchain runs the fingerprint command: its stdout is out.
func toolchain(out string) func([]string) ([]byte, int, bool, error) {
	return func([]string) ([]byte, int, bool, error) { return []byte(out), 0, false, nil }
}

var edited = map[string]string{"calc_test.go": "package calc // edited\n"}

// A check's outcome cache keeps each run for the next check of the same
// tree and toolchain (#348): opened once per check with the inputs all
// its runs share.
func TestStartKeepsRunsForTheNextCheck(t *testing.T) {
	root, dir := project(t), filepath.Join(t.TempDir(), "outcomes")
	base := outcomes.Run{Root: root, ExecPrefix: "docker compose run --rm -T go", Env: []string{"A=1"}}
	red := outcomes.Outcome{Result: lang.Red, Units: map[[2]string]bool{{"example.com/calc", "TestAdd"}: false}}
	outcomes.Start(dir, adapter{}, base, toolchain("go1.26.6")).Put(edited, goTest, red)

	if got, ok := outcomes.Start(dir, adapter{}, base, toolchain("go1.26.6")).Get(edited, goTest); !ok || got.Result != lang.Red {
		t.Errorf("the next check: got %+v (hit %v), want red", got, ok)
	}
	if _, ok := outcomes.Start(dir, adapter{}, base, toolchain("go1.26.7")).Get(edited, goTest); ok {
		t.Error("another toolchain: want a miss")
	}
	write(t, root, "calc.go", "package calc // changed\n")
	if _, ok := outcomes.Start(dir, adapter{}, base, toolchain("go1.26.6")).Get(edited, goTest); ok {
		t.Error("a file of the root changed: want a miss")
	}
}

// A mutation-tool call's report reads back byte for byte in the next check
// of the same tree and toolchain (#350).
func TestStartKeepsReportsForTheNextCheck(t *testing.T) {
	root, dir := project(t), filepath.Join(t.TempDir(), "outcomes")
	base := outcomes.Run{Root: root}
	report := []byte("{\"Killed\": [{\"ID\": \"1a2b\"}]}\n\x00\xff")
	outcomes.Start(dir, adapter{}, base, toolchain("go1.26.6")).PutReport(edited, mutago, report)

	got, ok := outcomes.Start(dir, adapter{}, base, toolchain("go1.26.6")).Report(edited, mutago)

	if !ok || !bytes.Equal(got, report) {
		t.Errorf("got %q (hit %v), want %q", got, ok, report)
	}
}

var mutago = outcomes.Of(func(func([]lang.Unit) time.Duration) []string {
	return []string{"mutago", "--match=^(Add)$", "./calc"}
})

// Without a fingerprint, a tree or a store, a check runs uncached: it
// keeps nothing and finds nothing.
func TestStartOff(t *testing.T) {
	failed := func(stdout []byte, exit int, timedOut bool, err error) func([]string) ([]byte, int, bool, error) {
		return func([]string) ([]byte, int, bool, error) { return stdout, exit, timedOut, err }
	}
	for name, c := range map[string]struct {
		cache   string
		adapter any
		missing bool // the root
		run     func([]string) ([]byte, int, bool, error)
	}{
		"adapter without fingerprint": {adapter: lang.Green},
		"fingerprint did not start":   {run: failed(nil, 0, false, errors.New("no sh"))},
		"fingerprint failed":          {run: failed([]byte("go1.26.6"), 1, false, nil)},
		"fingerprint timed out":       {run: failed(nil, 0, true, nil)},
		"root unreadable":             {missing: true},
		"no cache dir":                {cache: "-"},
		"store can't be opened":       {cache: "file"},
	} {
		t.Run(name, func(t *testing.T) {
			root, dir := project(t), filepath.Join(t.TempDir(), "outcomes")
			if c.adapter == nil {
				c.adapter = adapter{}
			}
			if c.run == nil {
				c.run = toolchain("go1.26.6")
			}
			if c.missing {
				root = filepath.Join(root, "missing")
			}
			switch c.cache {
			case "-": // no TODD_CACHE, no user cache dir
				dir = ""
				t.Setenv("XDG_CACHE_HOME", "")
				t.Setenv("HOME", "")
			case "file":
				parent := t.TempDir()
				write(t, parent, "file", "not a directory")
				dir = filepath.Join(parent, "file", "outcomes")
			}
			s := outcomes.Start(dir, c.adapter, outcomes.Run{Root: root}, c.run)
			s.Put(edited, goTest, outcomes.Outcome{Result: lang.Green})
			if _, ok := s.Get(edited, goTest); ok {
				t.Error("want a miss")
			}
			s.PutReport(edited, mutago, []byte("{}"))
			if _, ok := s.Report(edited, mutago); ok {
				t.Error("report: want a miss")
			}
		})
	}
}
