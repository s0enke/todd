package check

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// importOnlyToy is toy whose test file edits drop nothing beside the tests,
// as Go's edit that deletes an unused import (#1753).
type importOnlyToy struct{ toy.Toy }

func (importOnlyToy) TestFileEdit(old, new []byte) (lang.TestFileEdit, error) {
	return lang.TestFileEdit{}, nil
}

// A test edit that only deletes a line outside the tests is a step of a
// removal only when a removal exists since the last green (#1753): with no
// production change since then it is a plain test edit; after a deletion in
// production it is one, as before.
func TestEndsRemovalNeedsARemoval(t *testing.T) {
	const fee = "fee() {\n\tlocal f=$(($1 / 10))\n\tif [ \"$1\" -gt 100 ]; then\n\t\tf=0\n\tfi\n\techo $f\n}\n"
	const tests = ". ./fee.toy\n. ./other.toy\ntest_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\ntest_fee_free_above_100() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	content := strings.Replace(tests, ". ./other.toy\n", "", 1)
	for name, tc := range map[string]struct {
		prod string
		want bool
	}{
		"no production change": {fee, false},
		"a removal":            {strings.Replace(fee, "\tif [ \"$1\" -gt 100 ]; then\n\t\tf=0\n\tfi\n", "", 1), true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
			root := fixture.Committed(t, map[string]string{"fee.toy": fee, "fee_test.toy": tests})
			if err := base.Save(root, base.Record{
				Files:    map[string]string{"fee.toy": hash(fee), "fee_test.toy": hash(tests)},
				Contents: map[string]string{hash(fee): fee, hash(tests): tests},
			}); err != nil {
				t.Fatal(err)
			}
			if err := runwire.Kept.SaveHead(root, covermap.Taken{
				Tree: covermap.Tree{Files: map[string]string{"fee.toy": hash(fee)}},
				Map: lang.CoverageMap{Units: []lang.Unit{
					{Package: ".", Test: "test_fee", Ran: []lang.Block{{File: "fee.toy", From: 2, To: 2}, {File: "fee.toy", From: 6, To: 6}}},
					{Package: ".", Test: "test_fee_free_above_100", Ran: []lang.Block{{File: "fee.toy", From: 3, To: 4}}},
				}},
			}); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "fee.toy"), []byte(tc.prod), 0o644); err != nil {
				t.Fatal(err)
			}
			if got := endsRemoval(runwire.Kept, git.Adapter{}, importOnlyToy{}, runner.Config{Base: "HEAD"}, root, "fee_test.toy", content); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
