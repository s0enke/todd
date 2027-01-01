package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/before"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
)

// The own tests' test-passes deny names the files changed since the last
// green, from the record (#1403, roborev 1510 F5).
func TestOwnTestsFailedNamesTheChangedFiles(t *testing.T) {
	const (
		wrong = "test_sub() {\n\t[ \"$(sub 3 2)\" = 4 ]\n}\n"
		right = "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
		add   = "test_add() {\n\t[ 1 = 1 ]\n}\n"
		sub   = "sub() {\n\techo $(($1 - $2))\n}\n"
	)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	t.Setenv("TODD_EXEC", "")     // the tests run on the host
	root := fixture.Committed(t, map[string]string{"calc_test.toy": wrong, "other_test.toy": add, "sub.toy": sub})
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	sum := sha256.Sum256([]byte(""))
	record.Files["calc_test.toy"], record.Contents[hex.EncodeToString(sum[:])] = hex.EncodeToString(sum[:]), ""
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	c := headConfig()
	c.T0 = true // the record is the last green

	got := before.OwnTestsFailed(git.Adapter{}, othersToy{}, c, root, "calc_test.toy", right, []string{"test_sub"})

	if !strings.Contains(got.Verdict.Reason, "Changed since the last green") || !strings.Contains(got.Verdict.Reason, "other_test.toy") {
		t.Errorf("got %+v, want the changed files named", got)
	}
}
