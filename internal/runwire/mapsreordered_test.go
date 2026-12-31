package runwire

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// hashing is linking with a hash of the imports, and with no order of
// initialization.
type hashing struct {
	linking
	hash    string
	hashErr error
}

func (l hashing) ParseImportEdges([]byte) (map[string]string, error) {
	return map[string]string{".": l.hash}, l.hashErr
}

// ordering is hashing with an order of initialization: the command writes
// "order" and the package to the log, and then runs script beside its file
// .order.
type ordering struct {
	hashing
	file   string // where the command's file goes; "": .order
	script string
}

func (l ordering) InitOrderCommand(pkg string) *lang.Analysis {
	file := l.file
	if file == "" {
		file = ".order"
	}
	return &lang.Analysis{
		Files: map[string][]byte{file: []byte("dep\n")},
		Argv:  []string{"sh", "-c", `echo "order$1" >> "$0"; ` + l.script, l.log, pkg},
	}
}

func (ordering) ParseInitOrder(stdout []byte) ([]string, error) {
	order := strings.Fields(string(stdout))
	if len(order) == 0 {
		return nil, errors.New("no order")
	}
	return order, nil
}

// The map refresh as todd wires it reads the hash of the imports from the
// listing that it has already. It asks for the order of initialization in a
// copy of its own, and only if the hash is another one than in the kept map.
// Another order, or none, runs the package whole (#2233). A hash that cannot
// be read runs every unit. A language that has only one of the two keeps the
// rule of the links.
func TestMapsAsksForTheOrderOfInitialization(t *testing.T) {
	const same = "cat .order calc.toy" // the order of the kept map
	for _, tc := range []struct {
		name  string
		third func(l ordering) lang.Language
		want  []string // what the third map ran
	}{
		{"the same hash", func(l ordering) lang.Language { l.hash = "2"; return l }, []string{"list"}},
		{"the same order", func(l ordering) lang.Language { return l }, []string{"list", "order."}},
		{"another order", func(l ordering) lang.Language { l.script = "echo other"; return l }, []string{"list", "order.", "whole"}},
		{"an order that does not parse", func(l ordering) lang.Language { l.script = "true"; return l }, []string{"list", "order.", "whole"}},
		{"a command that prints and exits 1", func(l ordering) lang.Language { l.script += "; exit 1"; return l }, []string{"list", "order.", "whole"}},
		{"a file that cannot be written", func(l ordering) lang.Language { l.file, l.script = "calc.toy/x", "echo dep; cat calc.toy"; return l }, []string{"list", "whole"}},
		{"a hash that does not parse", func(l ordering) lang.Language { l.hashErr = errors.New("no hash"); return l }, []string{"list", "every"}},
		{"no order in the language", func(l ordering) lang.Language { return l.hashing }, []string{"list"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy":      "add() {\n\techo 1\n}\n",
				"calc_test.toy": ". ./calc.toy\ntest_all() {\n\t:\n}\n",
			})
			log := filepath.Join(t.TempDir(), "log")
			l := ordering{script: same}
			l.linking = linking{log: log, list: []string{"sh", "-c", `echo list >> "$0"`, log}, links: []string{"."}}
			ran := func(hash string, of func(ordering) lang.Language) []string {
				_ = os.Remove(log)
				l.hash = hash
				if a := runner.Maps(runner.Kept, git.Adapter{}, of(l), runner.LoadConfig()).Map(testrun.MapQ{Root: root}); a.Problem != "" {
					t.Fatalf("problem %q, want none", a.Problem)
				}
				b, _ := os.ReadFile(log)
				return strings.Fields(string(b))
			}
			as := func(l ordering) lang.Language { return l }

			first, second, third := ran("1", as), ran("2", as), ran("3", tc.third)

			if !slices.Equal(first, []string{"list", "every"}) || !slices.Equal(second, []string{"list", "order.", "whole"}) {
				t.Fatalf("the maps before ran %v and %v, want every unit, then the package whole after its first order", first, second)
			}
			if !slices.Equal(third, tc.want) {
				t.Errorf("ran %v, want %v", third, tc.want)
			}
		})
	}
}
