package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// With mutants off (#2261) no route judges what a test edit no longer
// detects: a weakening from green is allowed, and one that ends a cycle
// leaves the verdict to the gate.
func TestOfGatedMutantsOff(t *testing.T) {
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	weak := strings.Replace(toyTests, "[ \"$(sub 3 2)\" = 1 ]", ":", 1)
	broken := strings.Replace(toyTests, "[ \"$(sub 3 2)\" = 1 ]", "[ \"$(sub 3 2)\" = 9 ]", 1)
	green := judge.Allowed("refactor", judge.State{Result: lang.Green})
	gated := judge.Denied("over-implemented", "the gate ran")
	for _, tc := range []struct {
		name, disk string
		after      judge.State
		want       judge.Verdict
	}{
		{"from green", toyTests, judge.State{Result: lang.Green}, green},
		{"the end of a cycle", broken, judge.State{Result: lang.Green, TestsBackToLastGreen: true}, gated},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // macOS: os.UserCacheDir does not read XDG_CACHE_HOME
			files := map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests}
			root := fixture.Committed(t, files)
			record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
			for f, s := range files {
				record.Files[f], record.Contents[hash(s)] = hash(s), s
			}
			if err := base.Save(root, record); err != nil {
				t.Fatal(err)
			}
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), tc.disk)
			c := headConfig()
			c.MutantsOff = true

			got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", weak, tc.after, func() judge.Verdict { return gated })

			if got.Verdict != tc.want.Verdict || got.Cause != tc.want.Cause || got.After != tc.want.After {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

// Against the last green too, with mutants off no map is read and no run
// is made (#2261).
func TestLastGreenRunByMutantsOff(t *testing.T) {
	c := headConfig()
	c.MutantsOff = true

	got := lastGreenRunBy(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, t.TempDir(), "calc_test.toy", toyTests, func(lang.CoverageMap) lastGreenRun {
		t.Error("a run was made")
		return selectionRun{}
	})

	if got.Verdict != "allow" || got.Cause != "refactor" || got.After != lang.Green.String() {
		t.Errorf("got %+v, want allow refactor with green after it", got)
	}
}
