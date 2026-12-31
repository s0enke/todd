package result

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/staleness"
)

// pinned is toy with the toolchain fingerprint toolchain, whose package
// listing notes "deps" in log.
type pinned struct {
	toy.Toy
	toolchain, log string
}

func (k pinned) Fingerprint() []string { return []string{"echo", k.toolchain} }

func (k pinned) DepsCommand() []string {
	return append([]string{"sh", "-c", `echo deps >> "$1"; shift; exec "$@"`, "sh", k.log}, k.Toy.DepsCommand()...)
}

// built is a coverage map a test builds: of the tree with this calc.toy, by
// this toolchain, with one unit of its name that ran no code, ran units that
// ran calc.toy, failed units that failed and idle ones that ran no code.
type built struct {
	name, calc, toolchain string
	ran, failed, idle     int
}

// in is b as a map of the project at root.
func (b built) in(t *testing.T, root string) covermap.Taken {
	t.Helper()
	l := pinned{toolchain: b.toolchain}
	dir, problem := runner.ShadowWith(git.Adapter{}, root, map[string]string{"calc.toy": b.calc})
	if problem != "" {
		t.Fatal(problem)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	tree, err := staleness.Scan(git.Adapter{}, dir, l)
	if err != nil {
		t.Fatal(err)
	}
	tree.Environment = runner.MapEnvironment(l, config(), root)
	units := []lang.Unit{{Package: ".", Test: b.name}}
	for i := range b.ran {
		units = append(units, lang.Unit{Package: ".", Test: fmt.Sprintf("ran_%d", i), Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}})
	}
	for i := range b.failed {
		units = append(units, lang.Unit{Package: ".", Test: fmt.Sprintf("failed_%d", i), Failed: true})
	}
	for i := range b.idle {
		units = append(units, lang.Unit{Package: ".", Test: fmt.Sprintf("idle_%d", i)})
	}
	return covermap.Taken{Tree: tree, Map: lang.CoverageMap{Units: units, Packages: map[string]string{".": "."}}, Deps: map[string][]string{".": {"."}}}
}

// choiceRow is an "affected choice" row of the guard's log.
type choiceRow struct {
	Msg, Gate, Picked string
	LastGreen         int `json:"last_green"`
	Proven            []int
}

// choiceRows are the "affected choice" rows in the metrics file path, none
// without the file.
func choiceRows(t *testing.T, path string) []choiceRow {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var rows []choiceRow
	for line := range strings.Lines(string(b)) {
		var row choiceRow
		if json.Unmarshal([]byte(line), &row) == nil && row.Msg == "affected choice" {
			rows = append(rows, row)
		}
	}
	return rows
}

// The affected units of an edit are the fewest of those against the last
// green's map and, its gate open, against each proven map, each against the
// map's own tree (#1768, Q140). The gate is open if the last green's answer
// is more than 1 in 100 of its units. A tie goes to the last green, then to
// the newest proven map. The log has the size of each candidate set.
func TestChoose(t *testing.T) {
	const ours = "ours"
	green := func(ran int) *built {
		return &built{name: "green", calc: toyCalc, toolchain: ours, ran: ran, idle: 99 - ran}
	}
	damageNewest := func(t *testing.T, root string) {
		idx, _ := cachedir.Read[[]struct{ File string }](root, "proven-maps.json")
		if err := cachedir.Write(root, idx[0].File, "no map"); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		name     string
		green    *built
		proven   []built // oldest first, each of a tree of its own
		after    func(*testing.T, string)
		want     []string // nil: every unit
		from     string
		row      choiceRow
		listings int
	}{
		{"1 in 100: gate closed", green(1), []built{{name: "a", calc: toySwap, toolchain: ours}}, nil,
			[]string{"ran_0"}, "green", choiceRow{Gate: "closed", Picked: "last-green", LastGreen: 1}, 0},
		{"1 in 99: gate open", &built{name: "green", calc: toyCalc, toolchain: ours, ran: 1, idle: 97}, nil, nil,
			[]string{"ran_0"}, "green", choiceRow{Gate: "open", Picked: "last-green", LastGreen: 1}, 0},
		{"a proven map of the edited tree", green(2), []built{{name: "a", calc: toySwap, toolchain: ours, ran: 9}}, nil,
			[]string{}, "a", choiceRow{Gate: "open", Picked: "proven", LastGreen: 2, Proven: []int{0}}, 0},
		{"its failed units run again", green(4), []built{{name: "a", calc: toySwap, toolchain: ours, ran: 9, failed: 2}}, nil,
			[]string{"failed_0", "failed_1"}, "a", choiceRow{Gate: "open", Picked: "proven", LastGreen: 4, Proven: []int{2}}, 0},
		{"the fewest of three", green(4), []built{{name: "a", calc: toySub, toolchain: ours, ran: 2}, {name: "b", calc: toyCalc, toolchain: ours, ran: 1}, {name: "c", calc: toySwap, toolchain: ours, failed: 3}}, nil,
			[]string{"ran_0"}, "b", choiceRow{Gate: "open", Picked: "proven", LastGreen: 4, Proven: []int{3, 1, 2}}, 0},
		{"a tie with the last green", green(2), []built{{name: "a", calc: toySwap, toolchain: ours, failed: 2}}, nil,
			[]string{"ran_0", "ran_1"}, "green", choiceRow{Gate: "open", Picked: "last-green", LastGreen: 2, Proven: []int{2}}, 0},
		{"a tie of proven maps", green(2), []built{{name: "a", calc: toySub, toolchain: ours, ran: 1}, {name: "b", calc: toySwap, toolchain: ours, failed: 1}}, nil,
			[]string{"failed_0"}, "b", choiceRow{Gate: "open", Picked: "proven", LastGreen: 2, Proven: []int{1, 1}}, 0},
		{"another toolchain", green(3), []built{{name: "a", calc: toySub, toolchain: ours, failed: 2}, {name: "b", calc: toySwap, toolchain: "theirs"}}, nil,
			[]string{"failed_0", "failed_1"}, "a", choiceRow{Gate: "open", Picked: "proven", LastGreen: 3, Proven: []int{2}}, 0},
		{"an unreadable map", green(2), []built{{name: "a", calc: toySub, toolchain: ours, ran: 1}, {name: "b", calc: toySwap, toolchain: ours}}, damageNewest,
			[]string{"ran_0"}, "a", choiceRow{Gate: "open", Picked: "proven", LastGreen: 2, Proven: []int{1}}, 0},
		{"whole packages count each unit", green(2), []built{{name: "a", calc: "X=1\n" + toySwap, toolchain: ours, idle: 2}, {name: "b", calc: "X=2\n" + toySwap, toolchain: ours, idle: 3}}, nil,
			[]string{"ran_0", "ran_1"}, "green", choiceRow{Gate: "open", Picked: "last-green", LastGreen: 2, Proven: []int{4, 3}}, 1},
		{"no last green", nil, []built{{name: "a", calc: toySwap, toolchain: ours}}, nil,
			nil, "", choiceRow{Gate: "closed", Picked: "last-green"}, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			saveMaps(t, root, c.green, c.proven)
			if c.after != nil {
				c.after(t, root)
			}
			conf := config()
			conf.Metrics = filepath.Join(t.TempDir(), "metrics")
			conf.Listings = &runner.Listings{}

			ch, problem := choose(runwire.Kept, git.Adapter{}, pinned{toolchain: ours, log: log}, conf, root, map[string]string{"calc.toy": toySwap})
			defer func() { _ = os.RemoveAll(ch.dir) }()

			if problem != "" {
				t.Fatal(problem)
			}
			if units := testsOf(ch.units); !reflect.DeepEqual(units, c.want) {
				t.Errorf("units %q, want %q", units, c.want)
			}
			from := ""
			if len(ch.from.Map.Units) > 0 {
				from = ch.from.Map.Units[0].Test
			}
			if from != c.from {
				t.Errorf("against the map %q, want %q", from, c.from)
			}
			wantChoiceRow(t, conf.Metrics, c.row)
			if open := c.row.Gate == "open"; ch.wide != open {
				t.Errorf("wide %v, want %v", ch.wide, open)
			}
			if got := len(runs(t, log)); got != c.listings {
				t.Errorf("%d package listings, want %d", got, c.listings)
			}
			if calc, _ := os.ReadFile(filepath.Join(ch.dir, "calc.toy")); string(calc) != toySwap {
				t.Errorf("the copy has calc.toy %q, want the edit's", calc)
			}
		})
	}
}

// saveMaps saves green, if any, as the last green's map of root and proven,
// oldest first, as its proven maps.
func saveMaps(t *testing.T, root string, green *built, proven []built) {
	t.Helper()
	if green != nil {
		if err := runwire.Kept.SaveHead(root, green.in(t, root)); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range proven {
		if err := runwire.Kept.SaveProven(root, p.in(t, root)); err != nil {
			t.Fatal(err)
		}
	}
}

// testsOf are the tests of units: empty for none, nil for nil.
func testsOf(units []lang.Unit) []string {
	if units == nil {
		return nil
	}
	tests := []string{}
	for _, u := range units {
		tests = append(tests, u.Test)
	}
	return tests
}

// wantChoiceRow checks that want is the one choice in the metrics file path;
// a nil Proven stands for no candidate.
func wantChoiceRow(t *testing.T, path string, want choiceRow) {
	t.Helper()
	want.Msg = "affected choice"
	if want.Proven == nil {
		want.Proven = []int{}
	}
	if got := choiceRows(t, path); !reflect.DeepEqual(got, []choiceRow{want}) {
		t.Errorf("log %+v, want %+v", got, want)
	}
}

// A project that cannot be copied is the check's problem, in the copy's own
// words, and nothing is chosen.
func TestChooseCannotCopy(t *testing.T) {
	root := filepath.Join(t.TempDir(), "gone")
	_, want := runner.ShadowWith(git.Adapter{}, root, nil)
	if want == "" {
		t.Fatal("a missing project was copied")
	}
	conf := config()
	conf.Metrics = filepath.Join(t.TempDir(), "metrics")

	_, problem := choose(runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, nil)

	if problem != want {
		t.Errorf("problem %q, want %q", problem, want)
	}
	if got := choiceRows(t, conf.Metrics); len(got) != 0 {
		t.Errorf("log %+v, want no choice", got)
	}
}
