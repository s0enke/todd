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

// AskedUnits is toy whose units run notes the tests it is asked for, one
// line per run, and passes each, but a stop_ test, which fails and ends the
// run, as a failfast run does, and a gone_ test, which reports nothing. Its
// fingerprint lets a check store its runs.
type AskedUnits struct {
	toy.Toy
	Asked string
}

func (AskedUnits) Fingerprint() []string { return []string{"echo", "asked"} }

func (k AskedUnits) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	argv := []string{"sh", "-c", `log=$1; shift; echo "$*" >> "$log"; for t; do case $t in stop_*) echo "fail $t"; exit 0;; gone_*) ;; *) echo "pass $t";; esac; done`, "sh", k.Asked}
	for _, u := range units {
		argv = append(argv, u.Test)
	}
	return argv
}

// Commanded is toy whose every test run is argv. Its fingerprint lets a
// check store its runs (outcomes.Fingerprinter), as Go's does.
type Commanded struct {
	toy.Toy
	Argv []string
}

func (Commanded) Fingerprint() []string { return []string{"echo", "commanded"} }

func (k Commanded) FirstFailureCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return k.Argv
}

func (k Commanded) TestCommand(time.Duration) []string { return k.Argv }

func (k Commanded) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return k.Argv
}
