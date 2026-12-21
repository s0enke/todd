package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// treeListed is testPackaged for judgedTree's test (#1684) whose listing
// reads the tree it runs in: listed is no test package once calc.toy
// sources a file of it.
type treeListed struct{ testPackaged }

func (k treeListed) DepsCommand() []string {
	exit := "0"
	if k.fail {
		exit = "1"
	}
	return []string{"sh", "-c", `echo deps >> "$1"; grep -q "$2/" calc.toy 2>/dev/null || printf %s "$2"; exit "$3"`, "sh", k.log, k.listed, exit}
}

// A testing helper's file has the kind the listing of the judged tree gives
// it (#1684): whichever file the check judges, with or without a stored map
// that marks its dir, one listing. An adapter without test packages lists
// nothing.
func TestJudgedTreeListsTheTreeForEveryFile(t *testing.T) {
	for _, tc := range []struct {
		name   string
		plain  bool     // an adapter without test packages
		marked []string // the stored map's test packages; nil: no map
		listed string
		fail   bool
		gone   bool   // the tree cannot be copied
		edited string // the file the check judges
		want   lang.Kind
		runs   int
	}{
		{"a marked dir", false, []string{"fixture"}, "fixture", false, false, "fixture/fixture.toy", lang.Test, 1},
		{"no map", false, nil, "fixture", false, false, "fixture/fixture.toy", lang.Test, 1},
		{"a map that marks another dir", false, []string{"other"}, "fixture", false, false, "fixture/fixture.toy", lang.Test, 1},
		{"an edit of a test file", false, nil, "fixture", false, false, "fixture/fixture_test.toy", lang.Test, 1},
		{"an edit of a production file", false, nil, "fixture", false, false, "calc.toy", lang.Test, 1},
		{"a production package imports it now", false, []string{"fixture"}, "", false, false, "fixture/fixture.toy", lang.Production, 1},
		{"a listing that fails", false, nil, "fixture", true, false, "fixture/fixture.toy", lang.Production, 1},
		{"a tree that cannot be copied", false, nil, "fixture", false, true, "fixture/fixture.toy", lang.Production, 0},
		{"no test packages", true, nil, "fixture", false, false, "fixture/fixture.toy", lang.Production, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS (roborev 2716)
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
			var l lang.Language = treeListed{testPackaged{listed: tc.listed, log: log, fail: tc.fail}}
			if tc.plain {
				l = struct{ lang.Language }{toy.Toy{}} // toy's own TestPackager hidden
			}

			got := judgedTree(git.Adapter{}, l, runner.LoadConfig(), root, map[string]string{tc.edited: "seed() {\n\techo 1\n}\n"}).Classify("fixture/fixture.toy")

			b, _ := os.ReadFile(log)
			if runs := strings.Count(string(b), "deps"); got != tc.want || runs != tc.runs {
				t.Errorf("got %v, %d listings; want %v, %d", got, runs, tc.want, tc.runs)
			}
		})
	}
}

// The listing is of the tree with the edit (roborev 2716): an edit that
// makes a production file source the helper makes it production, though
// the tree without the edit lists it as a test package.
func TestJudgedTreeListsTheTreeWithTheEdit(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\t:\n}\n", "fixture/fixture.toy": "seed() {\n\t:\n}\n"})
	l := treeListed{testPackaged{listed: "fixture", log: filepath.Join(t.TempDir(), "runs")}}

	got := judgedTree(git.Adapter{}, l, runner.LoadConfig(), root, map[string]string{"calc.toy": ". ./fixture/fixture.toy\nadd() {\n\tseed\n}\n"})

	if kind := got.Classify("fixture/fixture.toy"); kind != lang.Production {
		t.Errorf("got %v, want production", kind)
	}
}
