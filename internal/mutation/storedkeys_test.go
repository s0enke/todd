package mutation

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The key of each stored report and answer is a contract with the stores on
// disk (#1596): the entry that a run stored is found under the key as it is
// spelled here, by another check.
func TestStoredKeys(t *testing.T) {
	every := func(lang.Mutant) bool { return true }
	stored := func(t *testing.T, c runner.Config, l lang.Language, root string, production bool, key []string) {
		t.Helper()
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		oc := c.Outcomes.Start(git.Adapter{}, c)
		if production {
			oc = oc.Production(func(path string) bool { return l.Classify(path) == lang.Test })
		}
		if _, _, ok := oc.ReportFrom(nil, func(func([]lang.Unit) time.Duration) []string { return key }); !ok {
			t.Errorf("nothing is stored under %q", key)
		}
	}
	t.Run("mutation report in parts", func(t *testing.T) {
		root, log := fixture.Committed(t, toolRoot), t.TempDir()+"/log"
		l := partResolving{list: "printf 'k A\\nk B\\nk C\\nk V\\n' > report", log: log}
		tool := partsRun{log: log}
		c := runner.Config{MutationTimeout: time.Minute, Cache: t.TempDir()}
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		if _, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(tool, c, root), c, escaped, root, ".", nil, nil); problem != "" {
			t.Fatal(problem)
		}
		n := runtime.GOMAXPROCS(0)
		for i := range n {
			argv, _ := tool.Mutation(".", nil)
			stored(t, c, l, root, false, append(argv, fmt.Sprintf("part %d/%d deal 2", i, n)))
		}
	})
	t.Run("mutation report", func(t *testing.T) {
		root, k, c, _, _ := mappedByStarted(t)
		if _, problem := SetBy(runwire.Broker, git.Adapter{}, k, plainSelection(k, c, root), c, k.ParseSurvivors, root, ".", nil, []string{"add"}); problem != "" {
			t.Fatal(problem)
		}
		argv, _ := k.Mutation(".", []string{"add"})
		stored(t, c, k, root, false, argv)
	})
	t.Run("check of a package without tests", func(t *testing.T) {
		root := checkingRoot(t)
		l := checking{runs: &[]lang.PassOneRun{}}
		c := checkingConfig(t, l, root)
		targets := map[string]cycle.Target{"calc": {Funcs: []string{"add"}}}
		if _, problem := PassOneBy(runwire.Broker, git.Adapter{}, targets, l, testlessSelection(l, c, root), c, root, nil, every); problem != "" {
			t.Fatal(problem)
		}
		argv, _ := l.MutantList("calc", []string{"add"})
		stored(t, c, l, root, true, append(argv, "pass-one check fp"))
	})
	t.Run("detection map, pass one", func(t *testing.T) {
		root, k, c, _, _ := mappedByStarted(t)
		targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}
		ids, _ := packageTestIDs(k, k, root, ".", nil)
		argv, _ := k.Mutation(".", []string{"add"})
		for _, tc := range []struct {
			name string
			l    lang.Language
			ids  string // in the key
		}{
			{"the answer holds the ids", k, ""},
			{"the key holds the ids", namesNoCatch{k, k, k}, "test_add=" + ids["test_add"] + "\ntest_sub=" + ids["test_sub"] + "\n"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				if _, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, targets, tc.l, plainSelection(tc.l, c, root), c, root, nil, every); problem != "" {
					t.Fatal(problem)
				}
				stored(t, c, tc.l, root, true, append([]string{"detection map, pass one", ".", "add", tc.ids}, argv...))
			})
		}
	})
	t.Run("detection map, pass two", func(t *testing.T) {
		t.Setenv("XDG_CACHE_HOME", t.TempDir())
		t.Setenv("HOME", t.TempDir()) // the user's cache on macOS
		root, _, c, add, _ := mappedByStarted(t)
		k := passTwoUnits{log: t.TempDir() + "/runs"}
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}}}}
		if _, _, problem := DetectedIn(git.Adapter{}, k, c, root, map[string]string{}, []lang.Mutant{add}, cov); problem != "" {
			t.Fatal(problem)
		}
		stored(t, c, k, root, true, []string{"detection map, pass two", "calc.toy", "calc.toy:2"})
	})
}

// The key of a run in part is that of the whole run and the hash of what it is
// spared, as JSON: [{"a":true},{"b":["TestB"]}] here (#2135).
func TestStoredKeyOfARunInPart(t *testing.T) {
	sp := spared{kept: map[string]bool{"a": true}, only: map[string][]string{"b": {"TestB"}}}

	got := sp.key()

	if want := []string{"spared f73f1ee70134586928c226a162277d6b85cd54b0e26943ca96718b111943dee3"}; !slices.Equal(got, want) {
		t.Errorf("key %q; want %q", got, want)
	}
}

// namesNoCatch is an adapter with test ids that is no lang.CatchNamer.
type namesNoCatch struct {
	lang.Language
	testIDer
	outcomes.Fingerprinter
}

// testlessSelection is the selection of a check of checkingRoot's tree.
func testlessSelection(l lang.Language, c runner.Config, root string) Selection {
	return BoundSelection(testruntest.MapOf(testlessCov()), l, c, root, nil, SelectionFacts{})
}

// The key of the helper's report is the argv of the run, then the helper's
// fingerprint, and "planned" for a run that has the coverage map (#1094).
func TestHelperArgv(t *testing.T) {
	for _, tc := range []struct {
		name string
		cov  lang.CoverageMap
		want string
	}{
		{"by the listing", lang.CoverageMap{}, "pass-one helper fp"},
		{"planned", lang.CoverageMap{Units: []lang.Unit{}}, "pass-one helper fp planned"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := helperArgv(listingFiles{}, preparingPassOne{}, tc.cov, ".", []string{"add"})

			if want := []string{"sh", "-c", "ls > report", tc.want}; !slices.Equal(got, want) {
				t.Errorf("key %q; want %q", got, want)
			}
		})
	}
}
