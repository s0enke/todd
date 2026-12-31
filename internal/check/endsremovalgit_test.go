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

// A production file git changed since the last green (a merge, a checkout)
// counts as part of the removal (#1246, Q86): it is no deletion of its record
// content, so no test the removal broke is known and deleting one does not end
// it. Fail-closed by design; one green step moves the record first.
func TestEndsRemovalWithAChangeGitMade(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const fee = "fee() {\n\tlocal f=$(($1 / 10))\n\tif [ \"$1\" -gt 100 ]; then\n\t\tf=0\n\tfi\n\techo $f\n}\n"
	const other = "other() {\n\techo 1\n}\n"
	const tests = ". ./fee.toy\ntest_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\ntest_fee_free_above_100() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	root := fixture.Committed(t, map[string]string{"fee.toy": fee, "other.toy": other, "fee_test.toy": tests})
	if err := base.Save(root, base.Record{
		Files:    map[string]string{"fee.toy": hash(fee), "other.toy": hash(other), "fee_test.toy": hash(tests)},
		Contents: map[string]string{hash(fee): fee, hash(other): other, hash(tests): tests},
	}); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"fee.toy": hash(fee), "other.toy": hash(other)}},
		Map: lang.CoverageMap{Units: []lang.Unit{
			{Package: ".", Test: "test_fee", Ran: []lang.Block{{File: "fee.toy", From: 2, To: 2}, {File: "fee.toy", From: 6, To: 6}}},
			{Package: ".", Test: "test_fee_free_above_100", Ran: []lang.Block{{File: "fee.toy", From: 3, To: 4}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	removed := strings.Replace(fee, "\tif [ \"$1\" -gt 100 ]; then\n\t\tf=0\n\tfi\n", "", 1)
	if err := os.WriteFile(filepath.Join(root, "fee.toy"), []byte(removed), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "other.toy"), []byte(other+"more() {\n\techo 2\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	content := strings.Replace(tests, "test_fee_free_above_100() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n", "", 1)
	if endsRemoval(runwire.Kept, git.Adapter{}, toy.Toy{}, runner.Config{Base: "HEAD"}, root, "fee_test.toy", content) {
		t.Error("deleting the broken test ended the removal; want not, git's change to other.toy is no deletion")
	}
}
