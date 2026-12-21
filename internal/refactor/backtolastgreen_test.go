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
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/result"
)

// A test edit that reaches green from a red tree and puts every test it
// touches back to the last green leaves the verdict to the cycle-end gate the
// caller runs (#1147); without the fact the red tree denies it test-passes.
func TestOfGatedBackToLastGreen(t *testing.T) {
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	broken := strings.Replace(toyTests, "[ \"$(sub 3 2)\" = 1 ]", "[ \"$(sub 3 2)\" = 9 ]", 1)
	gate := func() judge.Verdict { return judge.Denied("over-implemented", "the gate ran") }
	for _, tc := range []struct {
		name  string
		after judge.State
		cause string
	}{
		{"the tests are back to the last green", judge.State{Result: lang.Green, TestsBackToLastGreen: true}, "over-implemented"},
		{"the tests are not back to the last green", judge.State{Result: lang.Green}, "test-passes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			files := map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests}
			root := fixture.Committed(t, files)
			record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
			for f, s := range files {
				record.Files[f], record.Contents[hash(s)] = hash(s), s
			}
			if err := base.Save(root, record); err != nil {
				t.Fatal(err)
			}
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), broken) // a red tree before the edit

			got := OfGated(result.Kept, mutation.Kept, Kept, git.Adapter{}, toy.Toy{}, headConfig(), root, "calc_test.toy", toyTests, tc.after, gate)

			if got.Cause != tc.cause {
				t.Errorf("got %+v, want cause %s", got, tc.cause)
			}
		})
	}
}
