package check

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// testPackaged is toy whose package list prints listed, the test package
// dirs, and logs "deps" for each run; it fails with fail. Its code files in
// the dirs WithTestPackages gives it are test code.
type testPackaged struct {
	toy.Toy
	listed, log string
	fail        bool
	dirs        []string
}

func (k testPackaged) DepsCommand() []string {
	exit := "0"
	if k.fail {
		exit = "1"
	}
	return []string{"sh", "-c", `echo deps >> "$1"; printf %s "$2"; exit "$3"`, "sh", k.log, k.listed, exit}
}

func (testPackaged) ParseTestPackages(stdout []byte) ([]string, error) {
	return strings.Fields(string(stdout)), nil
}

func (k testPackaged) WithTestPackages(dirs []string) lang.Language {
	k.dirs = dirs
	return k
}

func (k testPackaged) Classify(path string) lang.Kind {
	if kind := k.Toy.Classify(path); kind != lang.Production || !slices.Contains(k.dirs, filepath.Dir(path)) {
		return kind
	}
	return lang.Test
}

// An edited code file is test code (#629) only if the map of the last
// green, else HEAD's, marks its package as a test package and a listing of
// the tree with the edit confirms it: a production package may import it
// now. Every other file is as the path says, without a run.
func TestClassifiedConfirmsTestPackagesOnTheEditedTree(t *testing.T) {
	for _, tc := range []struct {
		name   string
		plain  bool     // an adapter without test packages
		marked []string // the map's test packages; nil: no map
		listed string
		fail   bool
		gone   bool // the tree cannot be copied
		file   string
		want   lang.Kind
		runs   int
	}{
		{"confirmed", false, []string{"fixture"}, "fixture", false, false, "fixture/fixture.toy", lang.Test, 1},
		{"a production package imports it now", false, []string{"fixture"}, "", false, false, "fixture/fixture.toy", lang.Production, 1},
		{"a listing that fails", false, []string{"fixture"}, "fixture", true, false, "fixture/fixture.toy", lang.Production, 1},
		{"a tree that cannot be copied", false, []string{"fixture"}, "fixture", false, true, "fixture/fixture.toy", lang.Production, 0},
		{"not marked", false, []string{"other"}, "fixture", false, false, "fixture/fixture.toy", lang.Production, 0},
		{"no map", false, nil, "fixture", false, false, "fixture/fixture.toy", lang.Production, 0},
		{"a test file", false, []string{"fixture"}, "fixture", false, false, "fixture/fixture_test.toy", lang.Test, 0},
		{"no test packages", true, []string{"fixture"}, "fixture", false, false, "fixture/fixture.toy", lang.Production, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\t:\n}\n", "fixture/fixture.toy": "seed() {\n\t:\n}\n"})
			if tc.marked != nil {
				if err := covcache.SaveHead(root, covcache.Cache{TestPackages: tc.marked}); err != nil {
					t.Fatal(err)
				}
			}
			if tc.gone {
				if err := os.RemoveAll(root); err != nil {
					t.Fatal(err)
				}
			}
			log := filepath.Join(t.TempDir(), "runs")
			var l lang.Language = testPackaged{listed: tc.listed, log: log, fail: tc.fail}
			if tc.plain {
				l = struct{ lang.Language }{toy.Toy{}} // toy's own TestPackager hidden (#1684, roborev 2674)
			}

			got := classified(git.Adapter{}, l, runner.LoadConfig(), root, tc.file, "seed() {\n\techo 1\n}\n").Classify(tc.file)

			b, _ := os.ReadFile(log)
			if runs := strings.Count(string(b), "deps"); got != tc.want || runs != tc.runs {
				t.Errorf("got %v, %d listings; want %v, %d", got, runs, tc.want, tc.runs)
			}
		})
	}
}
