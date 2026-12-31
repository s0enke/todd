package check

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// firstPassing is toy whose runs note a line in the file ran: a run of
// units "units" and its packages, each of whose test_<package> passes; a
// run that stops at the first passing package (lang.FirstPass) "first" and
// its packages, of which only the first runs: its test passes if pass, else
// it runs none, as a package with only skipped tests. Its fingerprint lets
// a check store its runs.
type firstPassing struct {
	toy.Toy
	pass bool
	ran  string
}

func (k firstPassing) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	argv := []string{"sh", "-c", `log=$1; shift; echo "units $*" >> "$log"; for p; do echo "package $p"; echo "pass test_$p"; done`, "sh", k.ran}
	for _, u := range units {
		argv = append(argv, u.Package)
	}
	return argv
}

func (k firstPassing) FirstPassCommand(_ func([]lang.Unit) time.Duration, _, first []lang.Unit) []string {
	argv := []string{"sh", "-c", `log=$1; v=$2; shift 2; echo "first $*" >> "$log"; if [ "$v" = true ]; then echo "package $1"; echo "pass test_$1"; fi`, "sh", k.ran, strconv.FormatBool(k.pass)}
	for _, u := range first {
		argv = append(argv, u.Package)
	}
	return argv
}

func (firstPassing) Fingerprint() []string { return []string{"echo", "first-passing"} }

// The packages that fail whole after an edit with no result before it
// rerun on the tree before one at a time, the fastest in the last green's
// map first, until one passes (#418): it is broken, and the rest never
// run. If none passes, those not reached rerun plainly; a metrics line
// says how many were reached and whether that fallback ran. A rerun that
// cannot run is a final todd-error.
func TestTransitionStopsAtTheFirstPassingPackage(t *testing.T) {
	for _, tc := range []struct {
		name     string
		pass     bool
		late     bool
		ran      []string
		cause    string
		reached  float64
		fallback bool
	}{
		{"a package passes", true, false, []string{"first q p"}, "breaks-build", 1, false},
		{"none passes", false, false, []string{"first q p", "units q p"}, "breaks-build", 0, true},
		{"past the deadline", true, true, nil, "todd-error", -1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"other_test.toy": "test_other() {\n\t:\n}\n"})
			m := lang.CoverageMap{Units: []lang.Unit{
				{Package: "p", Test: "test_p", Elapsed: 2 * time.Millisecond},
				{Package: "q", Test: "test_q", Elapsed: time.Millisecond},
			}}
			k := firstPassing{pass: tc.pass, ran: filepath.Join(t.TempDir(), "ran")}
			c := runner.LoadConfig()
			c.Cache = t.TempDir()
			c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
			if err := runwire.Kept.SaveLastGreen(root, covermap.Taken{Tree: covermap.Tree{Environment: runner.MapEnvironment(k, c, root)}, Map: m}); err != nil {
				t.Fatal(err)
			}
			c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
			if tc.late {
				c.Until = time.Now().Add(-time.Second)
			}
			before := judge.State{Result: lang.Red}
			after := judge.State{Result: lang.Amber, Cause: "compile-error", Units: map[lang.UnitID]bool{{"p", ""}: false, {"q", ""}: false}}

			o := transition(runwire.Kept, git.Adapter{}, k, c, root, lang.Production, before, after)

			ran := ranLines(t, k.ran)
			reached, fallback := firstPassLogged(t, c.Metrics)
			if o.Next != judge.Final || o.Verdict.Cause != tc.cause || !slices.Equal(ran, tc.ran) || reached != tc.reached || fallback != tc.fallback {
				t.Errorf("got %v, ran %q, reached %v, fallback %v; want a final %s, %q, %v, %v", o, ran, reached, fallback, tc.cause, tc.ran, tc.reached, tc.fallback)
			}
		})
	}
}

// ranLines are the lines of the ran file, none before a run.
func ranLines(t *testing.T, path string) []string {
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

// firstPassLogged are the reached and fallback fields of the "first pass"
// metrics line; reached is -1 without one.
func firstPassLogged(t *testing.T, path string) (reached float64, fallback bool) {
	t.Helper()
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return -1, false
	}
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	for s := bufio.NewScanner(f); s.Scan(); {
		var rec map[string]any
		if json.Unmarshal(s.Bytes(), &rec) == nil && rec["msg"] == "first pass" {
			reached, _ = rec["reached"].(float64)
			fallback, _ = rec["fallback"].(bool)
			return reached, fallback
		}
	}
	return -1, false
}
