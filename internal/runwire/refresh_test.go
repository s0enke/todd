package runwire

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/staleness"
)

// refreshRow is what the log at conf.Metrics says of the map refresh: gate,
// picked, kept and proven, "" without such a line.
func refreshRow(t *testing.T, conf runner.Config) string {
	row := ""
	for _, r := range toytest.Records(t, conf.Metrics) {
		if r["msg"] == "map refresh" {
			row += fmt.Sprintf("%v %v %v %v", r["gate"], r["picked"], r["kept"], r["proven"])
		}
	}
	return row
}

// refreshed is toy with the toolchain fingerprint toolchain, whose coverage
// map run notes the tests it is asked for in asked and prints a pass for
// each: "every" stands for all.
type refreshed struct {
	toy.Toy
	toolchain string
	asked     *[]string
}

func (k refreshed) Fingerprint() []string { return []string{"echo", k.toolchain} }

func (k refreshed) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	names := []string{"every"}
	if only != nil {
		names = nil
		for _, u := range only {
			names = append(names, u.Test)
		}
	}
	*k.asked = append(*k.asked, names...)
	out := ""
	for _, n := range names {
		out += "pass " + n + "\n"
	}
	return &lang.Analysis{Argv: []string{"printf", "%s", out}}
}

// builtFrom is the name of the refreshMap whose units m took over, "" if
// none.
func builtFrom(m lang.CoverageMap) string {
	from := ""
	for _, u := range m.Units {
		if u.Test == "kept" || u.Test == "a" || u.Test == "b" || u.Test == "c" {
			from += u.Test
		}
	}
	return from
}

// refreshMap is a coverage map a test builds: of the tree with this
// calc.toy, by this toolchain, with one unit of its name that ran no code,
// ran units that ran calc.toy and idle ones that ran none.
type refreshMap struct {
	name, calc, toolchain string
	ran, idle             int
}

// in is b as a map of the project at root.
func (b refreshMap) in(t *testing.T, root string) covermap.Taken {
	t.Helper()
	l := refreshed{toolchain: b.toolchain}
	dir, problem := runner.ShadowWith(git.Adapter{}, root, map[string]string{"calc.toy": b.calc})
	if problem != "" {
		t.Fatal(problem)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	tree, err := staleness.Scan(git.Adapter{}, dir, l)
	if err != nil {
		t.Fatal(err)
	}
	tree.Environment = runner.MapEnvironment(l, runner.LoadConfig(), root)
	units := []lang.Unit{{Package: ".", Test: b.name}}
	for i := range b.ran {
		units = append(units, lang.Unit{Package: ".", Test: fmt.Sprintf("ran_%d", i), Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}})
	}
	for i := range b.idle {
		units = append(units, lang.Unit{Package: ".", Test: fmt.Sprintf("idle_%d", i)})
	}
	return covermap.Taken{Tree: tree, Map: lang.CoverageMap{Units: units, Packages: map[string]string{".": "."}}, Deps: map[string][]string{".": {"."}}}
}

// The coverage map refresh starts from the nearest kept map or, its gate
// open, from a proven map that leaves strictly fewer stale units (#1769,
// Q140). The gate is open if the kept map's are more than 1 in 100 of its
// units. A tie goes to the kept map, then to the newest proven map. A proven
// map of another toolchain is no base. The log has the size of each.
func TestRefreshBase(t *testing.T) {
	const ours = "ours"
	const was, now, other = "add() {\n\techo $(($1 + $2))\n}\n", "add() {\n\techo $(($2 + $1))\n}\n", "add() {\n\techo $(($1 - $2))\n}\n"
	kept := func(ran, idle int) *refreshMap {
		return &refreshMap{"kept", was, ours, ran, idle}
	}
	for _, c := range []struct {
		name   string
		kept   *refreshMap
		proven []refreshMap // oldest first, each of a tree of its own
		asked  []string
		from   string // the map the rest of the units are from: none for a full run
		row    string // gate, picked, kept, proven
	}{
		{"1 in 100: gate closed", kept(1, 98), []refreshMap{{"a", now, ours, 1, 0}}, []string{"ran_0"}, "kept", "closed kept 1 []"},
		{"1 in 99: gate open", kept(1, 97), nil, []string{"ran_0"}, "kept", "open kept 1 []"},
		{"nothing stale", &refreshMap{"kept", now, ours, 1, 0}, []refreshMap{{"a", now, ours, 1, 0}}, nil, "kept", ""},
		{"a proven map of the tree", kept(2, 0), []refreshMap{{"a", now, ours, 9, 0}}, nil, "a", "open proven 2 [0]"},
		{"the fewest of three", kept(4, 0), []refreshMap{{"a", other, ours, 3, 0}, {"b", was, ours, 1, 0}, {"c", "add() {\n\techo $(($1 * $2))\n}\n", ours, 3, 0}}, []string{"ran_0"}, "b", "open proven 4 [3 1 3]"},
		{"a tie with the kept map", kept(2, 0), []refreshMap{{"a", other, ours, 2, 0}}, []string{"ran_0", "ran_1"}, "kept", "open kept 2 [2]"},
		{"a tie of proven maps", kept(2, 0), []refreshMap{{"a", other, ours, 1, 0}, {"b", was, ours, 1, 0}}, []string{"ran_0"}, "b", "open proven 2 [1 1]"},
		{"another toolchain", kept(3, 0), []refreshMap{{"a", other, ours, 1, 0}, {"b", now, "theirs", 0, 0}}, []string{"ran_0"}, "a", "open proven 3 [1]"},
		{"the kept map of another toolchain", &refreshMap{"kept", now, "theirs", 2, 0}, []refreshMap{{"a", other, ours, 2, 0}}, []string{"ran_0", "ran_1"}, "a", "open proven 3 [2]"},
		{"every map of another toolchain", &refreshMap{"kept", now, "theirs", 2, 0}, []refreshMap{{"a", now, "theirs", 0, 0}}, []string{"every"}, "", "open kept 3 []"},
		{"no kept map", nil, []refreshMap{{"a", now, ours, 0, 0}}, []string{"every"}, "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
			root := fixture.Committed(t, map[string]string{"calc.toy": was, "calc_test.toy": ". ./calc.toy\ntest_add() {\n\t:\n}\n"})
			if c.kept != nil {
				if err := runner.Kept.Save(root, c.kept.in(t, root)); err != nil {
					t.Fatal(err)
				}
			}
			for _, p := range c.proven {
				if err := runner.Kept.SaveProven(root, p.in(t, root)); err != nil {
					t.Fatal(err)
				}
			}
			conf := runner.LoadConfig()
			conf.Metrics = filepath.Join(t.TempDir(), "metrics")
			var asked []string

			m, _, _, problem := coverageRun(git.Adapter{}, refreshed{toolchain: ours, asked: &asked}, conf, root, map[string]string{"calc.toy": now}, nil, false)

			if problem != "" || !slices.Equal(asked, c.asked) {
				t.Errorf("asked %q, problem %q; want %q", asked, problem, c.asked)
			}
			from := builtFrom(m)
			if from != c.from {
				t.Errorf("from the map %q, want %q", from, c.from)
			}
			row := refreshRow(t, conf)
			if row != c.row {
				t.Errorf("log %q, want %q", row, c.row)
			}
		})
	}
}
