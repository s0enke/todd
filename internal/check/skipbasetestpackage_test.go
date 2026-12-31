package check

import (
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// packager is a language that names the packages of the test files in
// packages, with no command, and notes the files it is asked for.
type packager struct {
	lang.Language
	packages map[string]string
	asked    *[]string
}

func (p packager) TestFilePackagesCommand(files []string) []string {
	*p.asked = append(*p.asked, files...)
	return nil
}

func (p packager) ParseTestFilePackages([]string, []byte) (map[string]string, error) {
	return p.packages, nil
}

// The language names the package of a changed test file the last green's map
// does not know (#1917). So a test of the same name that the edits broke in
// another package, sub's test_add, is judged, also if the changed test gave no
// unit: no build compiles its file, or the run has no result of it. A file
// the language does not know keeps the name's rule (#1422).
func TestSkipBaseAsksTheLanguageForAChangedTestsPackage(t *testing.T) {
	type units = map[lang.UnitID]bool
	const changed = "test_add() {\n\ttrue\n}\n"
	noMap := mapless{toy.Toy{}}
	other := map[string]string{"other/other_test.toy": "other"}
	for _, tc := range []struct {
		name          string
		l             lang.Language
		packages      map[string]string
		file, content string
		units         units
		cause, reason string // "" for none broken; a part of the reason
		asked         []string
	}{
		{"no build compiles the changed test", noMap, other, "other/other_test.toy", "#toy:build ignore\n" + changed, units{{"sub", "test_add"}: false}, "breaks-passing-test", "test_add passed before", []string{"other/other_test.toy"}},
		{"the changed test gives no unit", noMap, other, "other/other_test.toy", changed, units{{"sub", "test_add"}: false}, "breaks-passing-test", "test_add passed before", []string{"other/other_test.toy"}},
		{"both give a unit", noMap, other, "other/other_test.toy", changed, units{{"other", "test_add"}: true, {"sub", "test_add"}: false}, "breaks-passing-test", "test_add passed before", []string{"other/other_test.toy"}},
		{"only the changed test fails", noMap, other, "other/other_test.toy", changed, units{{"other", "test_add"}: false, {"sub", "test_add"}: true}, "", "", []string{"other/other_test.toy"}},
		{"the language does not know the file", noMap, nil, "other/other_test.toy", changed, units{{"other", "test_add"}: true, {"sub", "test_add"}: false}, "todd-error", "try the edit again", []string{"other/other_test.toy"}},
		{"the map lacks the file's dir", toy.Toy{}, map[string]string{"new/new_test.toy": "new"}, "new/new_test.toy", changed, units{{"sub", "test_add"}: false}, "breaks-passing-test", "test_add passed before", []string{"new/new_test.toy"}},
		{"the map knows the file's dir", toy.Toy{}, nil, "other/other_test.toy", changed, units{{"sub", "test_add"}: false}, "breaks-passing-test", "test_add passed before", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"other/other_test.toy": "test_add() {\n\t:\n}\n",
				"sub/sub_test.toy":     "test_add() {\n\t:\n}\n",
			})
			var asked []string
			l := packager{tc.l, tc.packages, &asked}
			if err := base.Skipped(git.Adapter{}, l, root); err != nil {
				t.Fatal(err)
			}
			after := judge.State{Result: lang.Red, Units: tc.units}

			v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, l, runner.ForEdit(git.Adapter{}, skipBaseConfig(), l, root), root, map[string]string{tc.file: tc.content}, after)

			if ok != (tc.cause != "") || v.Cause != tc.cause || !strings.Contains(v.Reason, tc.reason) {
				t.Errorf("got %+v, %v; want %q with %q", v, ok, tc.cause, tc.reason)
			}
			if !slices.Equal(asked, tc.asked) {
				t.Errorf("asked for %q, want %q", asked, tc.asked)
			}
		})
	}
}
