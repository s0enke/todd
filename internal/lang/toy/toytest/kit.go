// Package toytest holds the fakes over toy that the tests of the run package,
// of the plain adapter and of the wiring share (#1729).
package toytest

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// PassesAsked is toy whose coverage run reports a pass of each unit it is
// asked for, test_all if asked for every unit, and notes in Log the dir it
// ran in and what calc.toy holds there.
type PassesAsked struct {
	toy.Toy
	Log string
}

func (e PassesAsked) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	argv := []string{"sh", "-c", `{ pwd; cat calc.toy; } >> "$0"; for t; do echo "pass $t"; done`, e.Log}
	if only == nil {
		return &lang.Analysis{Argv: append(argv, "test_all")}
	}
	for _, u := range only {
		argv = append(argv, u.Test)
	}
	return &lang.Analysis{Argv: argv}
}

func NamesOf(units []lang.Unit) (names []string) {
	for _, u := range units {
		names = append(names, u.Test)
	}
	return names
}

func Bound(path string) lang.Bindings {
	return lang.Bindings{"calc.toy": {"add": {{Name: "x.F", Path: path}}}}
}

// UnitsBy is toy whose units command is the shell script it holds.
type UnitsBy struct {
	toy.Toy
	Script string
}

func (u UnitsBy) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", u.Script}}
}

// Records are the JSON lines in path.
func Records(t *testing.T, path string) []map[string]any {
	t.Helper()
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var recs []map[string]any
	for d := json.NewDecoder(f); d.More(); {
		var r map[string]any
		if err := d.Decode(&r); err != nil {
			t.Fatal(err)
		}
		recs = append(recs, r)
	}
	return recs
}

// AskedUnits is toy whose units run notes the tests it is asked for, one
// line per run, and passes each, but a stop_ test, which fails and ends the
// run, as a failfast run does, and a gone_ test, which reports nothing. Its
// fingerprint lets a check store its runs.
type AskedUnits struct {
	toy.Toy
	Asked string
}

func (k AskedUnits) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	argv := []string{"sh", "-c", `log=$1; shift; echo "$*" >> "$log"; for t; do case $t in stop_*) echo "fail $t"; exit 0;; gone_*) ;; *) echo "pass $t";; esac; done`, "sh", k.Asked}
	for _, u := range units {
		argv = append(argv, u.Test)
	}
	return argv
}

func (AskedUnits) Fingerprint() []string { return []string{"echo", "asked"} }

// AskedLines are the lines of the asked file, none before a run.
func AskedLines(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

// Commanded is toy whose every test run is argv. Its fingerprint lets a
// check store its runs (outcomes.Fingerprinter), as Go's does.
type Commanded struct {
	toy.Toy
	Argv []string
}

func (k Commanded) TestCommand(time.Duration) []string { return k.Argv }

func (k Commanded) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return k.Argv
}

func (k Commanded) FirstFailureCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return k.Argv
}

func (Commanded) Fingerprint() []string { return []string{"echo", "commanded"} }

// EmptyOnTimeout is toy whose coverage map run sleeps past any limit and
// whose parse reads no output as an empty map, without an error.
type EmptyOnTimeout struct{ toy.Toy }

func (EmptyOnTimeout) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sleep", "5"}}
}

func (EmptyOnTimeout) ParseUnits([]byte) (lang.CoverageMap, error) {
	return lang.CoverageMap{}, nil
}

// SeenOnly is toy whose units command passes test_seen.
type SeenOnly struct{ toy.Toy }

func (SeenOnly) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"echo", "pass test_seen"}}
}

// TellsUnseen is SeenOnly with a command of its own for an unseen tree,
// which does not build. It notes what that command was asked for.
type TellsUnseen struct {
	SeenOnly
	Limit *time.Duration
	Only  *[]lang.Unit
}

func (u TellsUnseen) UnitsOfUnseen(limit time.Duration, only []lang.Unit) *lang.Analysis {
	*u.Limit, *u.Only = limit, only
	return &lang.Analysis{Argv: []string{"echo", "build-failed unused.toy"}}
}

// FireNow is a limit's timer that has already fired (#1081). It fires every
// limit of a call: only for a call that runs one command.
func FireNow(time.Duration) <-chan time.Time {
	ch := make(chan time.Time)
	close(ch)
	return ch
}

// LookedUp is toy with a toolchain fingerprint: its check's outcome cache
// starts.
type LookedUp struct{ toy.Toy }

func (LookedUp) Fingerprint() []string { return []string{"echo", "looked up"} }
