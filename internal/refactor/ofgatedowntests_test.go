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
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/result"
)

// A test edit that reaches green from a red tree and touches only the
// cycle's own tests goes to the cycle-end gate when they fail at the last
// green too; when they pass there it is test-passes (#1403).
func TestOfGatedOwnTests(t *testing.T) {
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	broken := strings.Replace(toyTests, "[ \"$(sub 3 2)\" = 1 ]", "[ \"$(sub 3 2)\" = 4 ]", 1)
	gate := func() judge.Verdict { return judge.Denied("over-implemented", "the gate ran") }
	after := judge.State{Result: lang.Green, OwnTests: []string{"test_sub"}}
	for _, tc := range []struct {
		name  string
		files map[string]string
		cause string
	}{
		{"fails at the last green", map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests}, "over-implemented"},
		{"passes at the last green", map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "sub.toy": "# sub\n"}, "test-passes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
			t.Setenv("TODD_EXEC", "")     // the tests run on the host
			root := fixture.Committed(t, tc.files)
			record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
			for f, s := range tc.files {
				record.Files[f], record.Contents[hash(s)] = hash(s), s
			}
			if err := base.Save(root, record); err != nil {
				t.Fatal(err)
			}
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), broken) // a red tree before the edit
			c := headConfig()
			c.T0 = true // the record is the last green

			got := OfGated(result.Kept, mutation.Kept, Kept, git.Adapter{}, ownToy{}, c, root, "calc_test.toy", toyTests, after, gate)

			if got.Cause != tc.cause {
				t.Errorf("got %+v, want cause %s", got, tc.cause)
			}
		})
	}
}
