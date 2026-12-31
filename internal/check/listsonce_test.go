package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// treeLogged is toy whose dependency listing also adds a line to log: the
// .toy files in the root of the tree it lists, in name order, newlines as
// spaces.
type treeLogged struct {
	toy.Toy
	log string
}

func (k treeLogged) DepsCommand() []string {
	argv := k.Toy.DepsCommand()
	return []string{argv[0], argv[1], `{ cat *.toy | tr '\n' ' '; echo; } >> "$0"` + "\n" + argv[2], k.log}
}

func (k treeLogged) WithTestPackages(dirs []string) lang.Language {
	k.Toy = k.Toy.WithTestPackages(dirs).(toy.Toy)
	return k
}

// listed is how many listings ran of a tree with these files in its root.
func (k treeLogged) listed(files ...string) int {
	b, _ := os.ReadFile(k.log) // no listing: no log
	n := 0
	for line := range strings.Lines(string(b)) {
		if line == strings.ReplaceAll(strings.Join(files, ""), "\n", " ")+"\n" {
			n++
		}
	}
	return n
}

// A checkpoint lists the judged tree once and the base's tree once (#1834):
// the base's for HEAD's map and for the marks of its testing helper.
func TestCheckpointListsEachTreeOnce(t *testing.T) {
	const (
		add     = "add() {\n\techo $(($1 + $2))\n}\n"
		swapped = "add() {\n\techo $(($2 + $1))\n}\n"
		test    = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	)
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": test, "fixture/fixture.toy": "#toy:testing\nseed() {\n\techo 1\n}\n"})
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), swapped)
	l := treeLogged{log: filepath.Join(t.TempDir(), "listings")}

	if v := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, l, runner.LoadConfig(), root, "HEAD"); v.Verdict != "allow" || v.Cause != "refactor" {
		t.Fatalf("got %+v, want allow refactor", v)
	}

	if n := l.listed(swapped, test); n != 1 {
		t.Errorf("%d listings of the judged tree, want 1", n)
	}
	if n := l.listed(add, test); n != 1 {
		t.Errorf("%d listings of the base's tree, want 1", n)
	}
}

// An edit check that ends green lists the judged tree once (#1834), for a
// testing helper's kind and for the map it writes. So does a test edit that
// ends a removal, whose map is written from its own runs.
func TestEditCheckListsTheJudgedTreeOnce(t *testing.T) {
	const (
		fee     = "fee() {\n\tif [ \"$1\" -gt 100 ]; then\n\t\techo 0\n\t\treturn\n\tfi\n\tbase $1\n}\nbase() {\n\techo $(($1 / 10))\n}\n"
		removed = "fee() {\n\tbase $1\n}\nbase() {\n\techo $(($1 / 10))\n}\n"
		test    = ". ./fee.toy\ntest_fee() {\n\t[ -n \"$(fee 200)\" ]\n}\n"
		free    = "test_fee_free() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n"
		add     = "add() {\n\techo $(($1 + $2))\n}\n"
		swapped = "add() {\n\techo $(($2 + $1))\n}\n"
		addTest = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	)
	type edit struct{ file, content, cause string }
	for _, tc := range []struct {
		name   string
		files  map[string]string
		edits  []edit
		judged []string // the last edit's tree, its files in name order
	}{
		{"a refactor", map[string]string{"calc.toy": add, "calc_test.toy": addTest},
			[]edit{{"calc.toy", swapped, "refactor"}}, []string{swapped, addTest}},
		{"the end of a removal", map[string]string{"fee.toy": fee, "fee_test.toy": test + free},
			[]edit{{"fee.toy", removed, "removal"}, {"fee_test.toy", test, ""}}, []string{removed, test}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("TODD_EXEC", "")
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			tc.files["fixture/fixture.toy"] = "#toy:testing\nseed() {\n\techo 1\n}\n"
			root := fixture.Committed(t, tc.files)
			last, _ := base.Next(toy.Toy{}, base.Record{}, tc.files, base.Step{Allowed: true, Green: true, Judged: true})
			if err := base.Save(root, last); err != nil {
				t.Fatal(err)
			}
			l := treeLogged{log: filepath.Join(t.TempDir(), "listings")}

			for _, e := range tc.edits {
				v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, l, runner.LoadConfig(), root, e.file, e.content)
				if v.Verdict != "allow" || e.cause != "" && v.Cause != e.cause {
					t.Fatalf("%s: got %+v, want allow %s", e.file, v, e.cause)
				}
				fixture.WriteFile(t, filepath.Join(root, e.file), e.content)
			}

			if m, ok := base.Map(runwire.Kept, toy.Toy{}, runner.WithProject(git.Adapter{}, runner.LoadConfig(), root), root); !ok || m.Deps == nil || len(m.TestPackages) != 1 {
				t.Errorf("map %v with deps %v and test packages %q, want the helper's", ok, m.Deps, m.TestPackages)
			}
			if n := l.listed(tc.judged...); n != 1 {
				t.Errorf("%d listings of the judged tree, want 1", n)
			}
		})
	}
}
