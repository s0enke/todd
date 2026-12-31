package result

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/staleness"
)

// wideRun is toy whose coverage run prints cov, or hangs, and whose package
// listing notes "deps" in log and exits with depsExit; its one test package
// is kit.
type wideRun struct {
	toy.Toy
	cov, log, depsExit string
	hangs              bool
}

func (k wideRun) Units(time.Duration, []lang.Unit) *lang.Analysis {
	if k.hangs {
		return &lang.Analysis{Argv: []string{"sleep", "30"}}
	}
	return &lang.Analysis{Argv: []string{"printf", "%s", k.cov}}
}

func (k wideRun) DepsCommand() []string {
	return []string{"sh", "-c", `echo deps >> "$1"; exit "${2:-0}"`, "sh", k.log, k.depsExit}
}

func (wideRun) Fingerprint() []string { return []string{"echo", "wide"} }

func (wideRun) ParseTestPackages([]byte) ([]string, error) { return []string{"kit"}, nil }

func (k wideRun) WithTestPackages([]string) lang.Language { return k }

// lastGreenOf saves the map of root's tree, with units, as the one a check
// finds its affected tests against.
func lastGreenOf(t *testing.T, l lang.Language, root string, units []lang.Unit) {
	t.Helper()
	tree, err := staleness.Scan(git.Adapter{}, root, l)
	if err != nil {
		t.Fatal(err)
	}
	tree.Environment = runner.MapEnvironment(l, config(), root)
	if err := covcache.SaveHead(root, covermap.Taken{Tree: tree, Map: lang.CoverageMap{Units: units, Packages: map[string]string{".": ".", "other": "other"}}}); err != nil {
		t.Fatal(err)
	}
}

// provenIn are the proven maps of root, newest first.
func provenIn(root string) []covermap.Taken {
	var proven []covermap.Taken
	idx, _ := cachedir.Read[[]struct{ File string }](root, "proven-maps.json")
	for _, e := range idx {
		if c, ok := cachedir.Read[covermap.Taken](root, e.File); ok {
			proven = append(proven, c)
		}
	}
	return proven
}

// provenRow is a "proven map" row of the guard's log.
type provenRow struct {
	Msg, Gate, Why string
	Asked          int
	LastGreen      int `json:"last_green_units"`
	Ran            int
	Saved          bool
}

// provenRows are the "proven map" rows in the metrics file path.
func provenRows(t *testing.T, path string) []provenRow {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var rows []provenRow
	for line := range strings.Lines(string(b)) {
		var row provenRow
		if json.Unmarshal([]byte(line), &row) == nil && row.Msg == "proven map" {
			rows = append(rows, row)
		}
	}
	return rows
}

// hundred is a map's 100 units: test_add, two data sets of test_tab, a
// test_1 of another package, and test_1 to test_96.
func hundred() []lang.Unit {
	units := []lang.Unit{{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_tab/a"}, {Package: ".", Test: "test_tab/b"}, {Package: "other", Test: "test_1"}}
	for i := 1; i <= 96; i++ {
		units = append(units, lang.Unit{Package: ".", Test: fmt.Sprintf("test_%d", i)})
	}
	return units
}

// passes is what a coverage run prints if each of units passed.
func passes(units []lang.Unit) string {
	var cov strings.Builder
	for _, u := range units {
		fmt.Fprintf(&cov, "package %s\npass %s\n", u.Package, u.Test)
	}
	return cov.String()
}

// A coverage run saves a proven map if the affected tests are more than 1
// in 100 of the last green's units, a whole package counting each of its
// units, and the run was complete (#1767, Q140). The log says so, or why
// not. Each run lists the packages once before it (#2229); a closed gate or
// an incomplete run lists them no second time.
func TestCoverageRunSavesAProvenMap(t *testing.T) {
	named := func(tests ...string) []lang.Unit {
		units := []lang.Unit{}
		for _, test := range tests {
			units = append(units, lang.Unit{Package: ".", Test: test})
		}
		return units
	}
	inRoot := slices.DeleteFunc(hundred(), func(u lang.Unit) bool { return u.Package != "." })
	for _, c := range []struct {
		name     string
		units    []lang.Unit
		l        wideRun
		want     provenRow
		listings int
	}{
		{"2 in 100", named("test_add", "test_1"), wideRun{cov: "pass test_add\nfail test_1\n"}, provenRow{Gate: "open", Asked: 2, Ran: 2, Saved: true}, 2},
		{"1 in 100", named("test_1"), wideRun{cov: "pass test_1\n"}, provenRow{Gate: "closed", Asked: 1, Ran: 1, Why: "gate-closed"}, 1},
		{"no affected test", named(), wideRun{}, provenRow{Gate: "closed", Why: "gate-closed"}, 1},
		{"a whole package", []lang.Unit{{Package: "."}}, wideRun{cov: passes(inRoot)}, provenRow{Gate: "open", Asked: 99, Ran: 99, Saved: true}, 2},
		{"a table and its data sets", named("test_tab"), wideRun{cov: "pass test_tab/a\npass test_tab/b\npass test_tab/c\n"}, provenRow{Gate: "open", Asked: 2, Ran: 3, Saved: true}, 2},
		{"a test the map does not have", named("test_1", "test_new"), wideRun{cov: "pass test_1\npass test_new\n"}, provenRow{Gate: "open", Asked: 2, Ran: 2, Saved: true}, 2},
		{"every test", nil, wideRun{cov: passes(hundred())}, provenRow{Gate: "open", Asked: 100, Ran: 100, Saved: true}, 2},
		{"every test, none ran", nil, wideRun{}, provenRow{Gate: "open", Asked: 100, Why: "unrun"}, 1},
		{"a test without a result", named("test_1", "test_2"), wideRun{cov: "pass test_1\n"}, provenRow{Gate: "open", Asked: 2, Ran: 1, Why: "unrun"}, 1},
		{"a failed run", named("test_1", "test_2"), wideRun{cov: toyNoMap}, provenRow{Gate: "open", Asked: 2, Why: "run-failed"}, 1},
		{"a timeout", named("test_1", "test_2"), wideRun{hangs: true}, provenRow{Gate: "open", Asked: 2, Why: "timeout"}, 1},
		{"no package list", named("test_add", "test_1"), wideRun{cov: "pass test_add\npass test_1\n", depsExit: "1"}, provenRow{Gate: "open", Asked: 2, Ran: 2, Why: "deps"}, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			l := c.l
			l.log = log
			lastGreenOf(t, l, root, hundred())
			conf := config()
			conf.Metrics = filepath.Join(t.TempDir(), "metrics")
			if l.hangs {
				conf.After = func(d time.Duration) <-chan time.Time {
					if len(runs(t, log)) == 0 { // the listing before the run ends
						return time.After(d)
					}
					fired := make(chan time.Time)
					close(fired)
					return fired
				}
			}

			_, _, _ = coverageRun(git.Adapter{}, l, conf, root, map[string]string{"calc.toy": toySwap}, c.units)

			c.want.Msg, c.want.LastGreen = "proven map", 100
			if got := provenRows(t, conf.Metrics); !slices.Equal(got, []provenRow{c.want}) {
				t.Errorf("log %+v, want %+v", got, c.want)
			}
			if got := len(provenIn(root)); (got == 1) != c.want.Saved {
				t.Errorf("%d proven maps, want one: %v", got, c.want.Saved)
			}
			if got := len(runs(t, log)); got != c.listings {
				t.Errorf("%d package listings, want %d", got, c.listings)
			}
		})
	}
}

// askedWide is wideRun that notes the units its coverage run is asked for.
type askedWide struct {
	wideRun
	seen *[]lang.Unit
}

func (k askedWide) Units(d time.Duration, units []lang.Unit) *lang.Analysis {
	*k.seen = units
	return k.wideRun.Units(d, units)
}

// The coverage run asks for the affected units, and for every unit (nil) if
// all are affected. One of 99 units opens the gate.
func TestCoverageRunAsksForItsUnits(t *testing.T) {
	add := lang.Unit{Package: ".", Test: "test_add"}
	for _, c := range []struct {
		name  string
		units []lang.Unit
		ran   []lang.Unit // the units with a result
		asked int
	}{
		{"one unit", []lang.Unit{add}, []lang.Unit{add}, 1},
		{"a whole package", []lang.Unit{add, {Package: "other"}}, []lang.Unit{add, {Package: "other", Test: "test_1"}}, 2},
		{"every unit", nil, hundred()[:99], 99},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			var seen []lang.Unit
			l := askedWide{wideRun{cov: passes(c.ran), log: log}, &seen}
			lastGreenOf(t, l, root, hundred()[:99])
			conf := config()
			conf.Metrics = filepath.Join(t.TempDir(), "metrics")
			shadow, problem := runner.ShadowWith(git.Adapter{}, root, nil)
			if problem != "" {
				t.Fatal(problem)
			}
			defer func() { _ = os.RemoveAll(shadow) }()
			kept, err := staleness.Scan(git.Adapter{}, shadow, l) // the run's tree: root has .git too
			if err != nil {
				t.Fatal(err)
			}
			kept.Environment = runner.MapEnvironment(l, config(), root)
			if err := covcache.Save(root, covermap.Taken{Tree: kept, Map: lang.CoverageMap{Units: []lang.Unit{add}, Packages: map[string]string{".": "."}}, Deps: map[string][]string{".": {"."}}}); err != nil {
				t.Fatal(err)
			}

			_, _, _ = coverageRun(git.Adapter{}, l, conf, root, nil, c.units)

			if !slices.EqualFunc(seen, c.units, func(a, b lang.Unit) bool { return a.Package == b.Package && a.Test == b.Test }) {
				t.Errorf("asked for %v, want %v", seen, c.units)
			}
			want := []provenRow{{Msg: "proven map", Gate: "open", Asked: c.asked, LastGreen: 99, Ran: len(c.ran), Saved: true}}
			if got := provenRows(t, conf.Metrics); !slices.Equal(got, want) {
				t.Errorf("log %+v, want %+v", got, want)
			}
		})
	}
}

// Without a map of the last green nothing says how wide the run was: the
// gate is closed. A proven map that cannot be written is not saved, and the
// log says so.
func TestCoverageRunSavesNoProvenMap(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(t *testing.T, l lang.Language, root string)
		want  provenRow
	}{
		{"no last green", func(*testing.T, lang.Language, string) {}, provenRow{Gate: "closed", Why: "gate-closed"}},
		{"no write", func(t *testing.T, l lang.Language, root string) {
			lastGreenOf(t, l, root, hundred())
			index, _ := cachedir.Path(root, "proven-maps.json")
			if err := os.Mkdir(index, 0o755); err != nil {
				t.Fatal(err)
			}
		}, provenRow{Gate: "open", Asked: 100, LastGreen: 100, Why: "write"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			l := wideRun{cov: passes(hundred()), log: log}
			conf := config()
			conf.Metrics = filepath.Join(t.TempDir(), "metrics")
			c.setup(t, l, root)

			ran, timedOut, problem := coverageRun(git.Adapter{}, l, conf, root, map[string]string{"calc.toy": toySwap}, nil)

			if len(ran) != 100 || timedOut || problem != "" {
				t.Errorf("ran %v, timed out %v, problem %q; want the run's 100 units", ran, timedOut, problem)
			}
			c.want.Msg, c.want.Ran = "proven map", 100
			if got := provenRows(t, conf.Metrics); !slices.Equal(got, []provenRow{c.want}) {
				t.Errorf("log %+v, want %+v", got, c.want)
			}
			if got := provenIn(root); len(got) != 0 {
				t.Errorf("%d proven maps, want none", len(got))
			}
		})
	}
}

// listsCalc is wideRun whose package listing notes the calc.toy it finds.
type listsCalc struct{ wideRun }

func (k listsCalc) DepsCommand() []string {
	return []string{"sh", "-c", `cat calc.toy > "$1"`, "sh", k.log}
}

// Another session may change a file after the check made its copy and before
// the coverage run makes its own. The proven map has the tree and the
// package links of the run's copy, which its results are of (#1767).
func TestProvenMapIsOfTheRunsCopy(t *testing.T) {
	root, log := toyProject(t)
	l := listsCalc{wideRun{cov: passes(hundred()), log: log}}
	lastGreenOf(t, l, root, hundred())
	if err := os.WriteFile(filepath.Join(root, "calc.toy"), []byte(toySwap), 0o644); err != nil {
		t.Fatal(err)
	}

	_, _, _ = coverageRun(git.Adapter{}, l, config(), root, nil, nil)

	proven := provenIn(root)
	if len(proven) != 1 || proven[0].Tree.Files["calc.toy"] != covermap.FileHash([]byte(toySwap)) {
		t.Errorf("%d proven maps, want one of the tree with the change", len(proven))
	}
	if listed, _ := os.ReadFile(log); string(listed) != toySwap {
		t.Errorf("listed the packages of a copy with calc.toy %q, want %q", listed, toySwap)
	}
}

// leavesProfile is wideRun whose coverage run leaves a file in the tree.
type leavesProfile struct{ wideRun }

func (k leavesProfile) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", `echo x > profile; printf %s "$0"`, k.cov}}
}

// The proven map's listing is of the tree the run began with (#1834): if
// the check listed that tree before, the run lists nothing, whatever it
// leaves in its copy.
func TestProvenMapTakesTheChecksListing(t *testing.T) {
	root, log := toyProject(t)
	l := leavesProfile{wideRun{cov: passes(hundred()), log: log}}
	lastGreenOf(t, l, root, hundred())
	conf := config()
	conf.Listings = &runner.Listings{}
	shadow, problem := runner.ShadowWith(git.Adapter{}, root, nil)
	if problem != "" {
		t.Fatal(problem)
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	if _, _, _, err := conf.List(shadow, l.DepsCommand()); err != nil {
		t.Fatal(err)
	}

	_, _, _ = coverageRun(git.Adapter{}, l, conf, root, nil, nil)

	if got := len(provenIn(root)); got != 1 {
		t.Errorf("%d proven maps, want 1", got)
	}
	if got := len(runs(t, log)); got != 1 {
		t.Errorf("%d package listings, want the check's one", got)
	}
}

// A run of whole packages that reports no test at all proves nothing: the
// verdict runs every test then (#277), and no proven map is saved.
func TestCoverageRunOfWholePackagesNoneRan(t *testing.T) {
	root, log := toyProject(t)
	l := wideRun{log: log}
	lastGreenOf(t, l, root, hundred())
	conf := config()
	conf.Metrics = filepath.Join(t.TempDir(), "metrics")

	_, _, _ = coverageRun(git.Adapter{}, l, conf, root, nil, []lang.Unit{{Package: "."}})

	want := []provenRow{{Msg: "proven map", Gate: "open", Asked: 99, LastGreen: 100, Why: "unrun"}}
	if got := provenRows(t, conf.Metrics); !slices.Equal(got, want) {
		t.Errorf("log %+v, want %+v", got, want)
	}
}

// greenMoves is wideRun whose last green moves while its coverage run is on,
// as a check of another session moves it.
type greenMoves struct {
	wideRun
	move func()
}

func (k greenMoves) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	k.move()
	return k.wideRun.ParseUnits(stdout)
}

// The affected units are those against the last green's map from before the
// run: the gate and the carried results take that map too, also if the last
// green moves during the run.
func TestCoverageRunTakesTheLastGreenFromBeforeIt(t *testing.T) {
	root, log := toyProject(t)
	l := greenMoves{wideRun: wideRun{cov: "pass test_add\npass test_1\n", log: log}}
	l.move = func() { lastGreenOf(t, l.wideRun, root, []lang.Unit{{Package: ".", Test: "test_add"}}) }
	lastGreenOf(t, l.wideRun, root, hundred())
	conf := config()
	conf.Metrics = filepath.Join(t.TempDir(), "metrics")

	_, _, _ = coverageRun(git.Adapter{}, l, conf, root, nil, []lang.Unit{{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_1"}})

	want := []provenRow{{Msg: "proven map", Gate: "open", Asked: 2, LastGreen: 100, Ran: 2, Saved: true}}
	if got := provenRows(t, conf.Metrics); !slices.Equal(got, want) {
		t.Errorf("log %+v, want %+v", got, want)
	}
	if proven := provenIn(root); len(proven) != 1 || len(proven[0].Map.Units) != 100 {
		t.Errorf("%d proven maps, want one with the 100 units of the last green before the run", len(proven))
	}
}

// A kept map's results are not proven for its tree (Q140): the proven map
// takes a unit that did not run from the last green's map, never from the
// kept map that the run brought up to date.
func TestProvenMapHasNoKeptResults(t *testing.T) {
	root, log := toyProject(t)
	l := wideRun{cov: "pass test_add\n", log: log}
	add, keep := lang.Unit{Package: ".", Test: "test_add"}, lang.Unit{Package: ".", Test: "test_keep"}
	lastGreenOf(t, l, root, []lang.Unit{add, keep})
	shadow, problem := runner.ShadowWith(git.Adapter{}, root, nil)
	if problem != "" {
		t.Fatal(problem)
	}
	defer func() { _ = os.RemoveAll(shadow) }()
	tree, err := staleness.Scan(git.Adapter{}, shadow, l) // the run's tree: root has .git too
	if err != nil {
		t.Fatal(err)
	}
	tree.Environment = runner.MapEnvironment(l, config(), root)
	kept := lang.CoverageMap{Units: []lang.Unit{add, {Package: ".", Test: "test_keep", Failed: true}, {Package: ".", Test: "test_kept_only"}}, Packages: map[string]string{".": "."}}
	if err := covcache.Save(root, covermap.Taken{Tree: tree, Map: kept, Deps: map[string][]string{".": {"."}}}); err != nil {
		t.Fatal(err)
	}

	_, _, _ = coverageRun(git.Adapter{}, l, config(), root, nil, []lang.Unit{add})

	proven := provenIn(root)
	if len(proven) != 1 {
		t.Fatalf("%d proven maps, want 1", len(proven))
	}
	got := map[string]bool{}
	for _, u := range proven[0].Map.Units {
		got[u.Test] = u.Failed
	}
	if want := map[string]bool{"test_add": false, "test_keep": false}; !maps.Equal(got, want) {
		t.Errorf("units (failed) %v, want %v", got, want)
	}
}

// A proven map has the run's results, those of new tests too, and, for the
// units not affected, those of the last green's map, on the lines of the
// run's tree (#1767). It has the tree's files, package links and test
// packages, and what its tests run in (Q88).
func TestProvenMapHoldsTheRunsTree(t *testing.T) {
	root, log := toyProject(t)
	l := wideRun{cov: "ran calc.toy 5\nfail test_add\npass test_tab/b\npackage other\npass test_new\n", log: log}
	lastGreenOf(t, l, root, []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: ".", Test: "test_keep", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
	})
	content := "neg() {\n\techo 1\n}\n" + toyCalc // add moves 3 lines down

	_, _, _ = coverageRun(git.Adapter{}, l, config(), root, map[string]string{"calc.toy": content}, []lang.Unit{{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_tab"}, {Package: "other"}})

	proven := provenIn(root)
	if len(proven) != 1 {
		t.Fatalf("%d proven maps, want 1", len(proven))
	}
	got := map[string]string{}
	for _, u := range proven[0].Map.Units {
		got[u.Package+":"+u.Test] = fmt.Sprint(u.Failed, u.Ran)
	}
	want := map[string]string{
		".:test_add":     fmt.Sprint(true, []lang.Block{{File: "calc.toy", From: 5, To: 5}}),
		".:test_keep":    fmt.Sprint(false, []lang.Block{{File: "calc.toy", From: 4, To: 6}}),
		".:test_tab/b":   fmt.Sprint(false, []lang.Block(nil)),
		"other:test_new": fmt.Sprint(false, []lang.Block(nil)),
	}
	if !maps.Equal(got, want) {
		t.Errorf("units %v, want %v", got, want)
	}
	tree := proven[0].Tree
	if tree.Files["calc.toy"] != covermap.FileHash([]byte(content)) || tree.Environment == "" || tree.Environment != runner.MapEnvironment(l, config(), root) {
		t.Errorf("calc.toy %q, environment %q; want those of the run's tree", tree.Files["calc.toy"], tree.Environment)
	}
	if deps := proven[0].Deps; !slices.Equal(deps["."], []string{"."}) || !slices.Equal(proven[0].TestPackages, []string{"kit"}) {
		t.Errorf("deps %v, test packages %v; want . linking itself, and kit", deps, proven[0].TestPackages)
	}
}
