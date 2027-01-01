package refactor

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The judging of the tests changed since the last green keys the answers
// of a package on what its tests reach (#1800): of two production edits,
// the second reuses them if it is outside the reach, and runs pass one
// again if it is inside. The first edit is on disk by then, and the last
// green did not move.
func TestChangedTestsSinceKeepsAnswersOverAnEditOutsideTheReach(t *testing.T) {
	in := func(dir, source string) string { return strings.Replace(source, "./calc.toy", "./"+dir+"/calc.toy", 1) }
	const one = "one() {\n\techo 1\n}\n"
	type edit struct{ file, content string }
	otherTwo := edit{"other/other.toy", strings.Replace(one, "1", "2", 1)}
	otherThree := edit{"other/other.toy", strings.Replace(one, "1", "3", 1)}
	swapped := strings.Replace(sinceCalc, "$1 + $2", "$2 + $1", 1)
	for name, tc := range map[string]struct {
		changed []string // the packages with a test changed since the last green
		edits   [2]edit
		want    []string
	}{
		"outside": {
			[]string{"calc"},
			[2]edit{otherTwo, otherThree},
			[]string{"store miss reach", "store hit reach"},
		},
		"outside two packages": {
			[]string{"calc", "near"},
			[2]edit{otherTwo, otherThree},
			[]string{"store miss reach", "store miss reach", "store hit reach", "store hit reach"},
		},
		"outside, after an edit of the package itself": {
			[]string{"calc"},
			[2]edit{{"calc/calc.toy", swapped}, otherTwo},
			[]string{"store miss reach", "store hit reach"},
		},
		"inside": {
			[]string{"calc"},
			[2]edit{{"near/calc.toy", swapped}, {"near/calc.toy", strings.Replace(sinceCalc, "$1 + $2", "$1 + $2 + 0", 1)}},
			[]string{"store miss reach", "store miss reach"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			calcTests := in("calc", sinceTests)
			if name == "inside" { // calc's tests link near too
				calcTests = ". ./near/calc.toy\n" + calcTests
			}
			files := map[string]string{
				"calc/calc.toy":      sinceCalc,
				"calc/calc_test.toy": calcTests,
				"near/calc.toy":      sinceCalc,
				"near/calc_test.toy": in("near", sinceTests),
				"other/other.toy":    one,
			}
			root := fixture.Committed(t, files)
			record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
			for f, s := range files {
				hash := covermap.FileHash([]byte(s))
				record.Files[f], record.Contents[hash] = hash, s
			}
			if err := base.Save(root, record); err != nil {
				t.Fatal(err)
			}
			for _, pkg := range tc.changed {
				f := pkg + "/calc_test.toy"
				fixture.WriteFile(t, filepath.Join(root, f), strings.Replace(files[f], "= 1 ]", "= 1 ] && [ \"$(sub 5 2)\" = 3 ]", 1))
			}
			c := headConfig()
			c.Cache, c.Metrics = t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")

			for _, e := range tc.edits {
				c.Outcomes = &runner.OutcomeCache{Lang: readsKnown{}, Root: root}
				if v := judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, readsKnown{}, c, root, e.file, e.content)); v.Verdict != "allow" {
					t.Fatalf("got %s %q (%s), want allow", v.Verdict, v.Cause, v.Reason)
				}
				fixture.WriteFile(t, filepath.Join(root, e.file), e.content)
			}

			if lines := passOneLines(t, c.Metrics); !slices.Equal(lines, tc.want) {
				t.Errorf("lines %v, want %v", lines, tc.want)
			}
		})
	}
}
