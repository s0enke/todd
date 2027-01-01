package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/before"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
)

// At the last green's production the edited test file stays the edit's, even
// when it changed since the last green: only production goes back (#1403).
// The last green's test file holds a wrong expectation, the edit a right one,
// so the run passes there and the edit is test-passes.
func TestOwnTestsFailedKeepsTheEditedTestFile(t *testing.T) {
	const (
		wrong = "test_sub() {\n\t[ \"$(sub 3 2)\" = 4 ]\n}\n"
		other = "test_sub() {\n\t[ \"$(sub 3 2)\" = 42 ]\n}\n"
		right = "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
		sub   = "sub() {\n\techo $(($1 - $2))\n}\n"
	)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	t.Setenv("TODD_EXEC", "")     // the tests run on the host
	root := fixture.Committed(t, map[string]string{"calc.toy": "v2\n", "calc_test.toy": wrong, "sub.toy": sub})
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range map[string]string{"calc.toy": "v2\n", "calc_test.toy": other, "sub.toy": sub} {
		sum := sha256.Sum256([]byte(s))
		h := hex.EncodeToString(sum[:])
		record.Files[f], record.Contents[h] = h, s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	c := headConfig()
	c.T0 = true // the record is the last green

	got := before.OwnTestsFailed(git.Adapter{}, ownToy{}, c, root, "calc_test.toy", right, []string{"test_sub"})

	if got.Verdict.Cause != "test-passes" {
		t.Errorf("got %+v, want test-passes", got)
	}
}
