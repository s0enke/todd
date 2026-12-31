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

// After a removal since the last green, a test edit that deletes a test it
// broke ends it; deleting a test it did not break does not (#1001). The
// broken tests come from the record and the last green's map.
func TestEndsRemoval(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const fee = "fee() {\n\tlocal f=$(($1 / 10))\n\tif [ \"$1\" -gt 100 ]; then\n\t\tf=0\n\tfi\n\techo $f\n}\n"
	const tests = ". ./fee.toy\ntest_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\ntest_fee_free_above_100() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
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
	removed := strings.Replace(fee, "\tif [ \"$1\" -gt 100 ]; then\n\t\tf=0\n\tfi\n", "", 1)
	if err := os.WriteFile(filepath.Join(root, "fee.toy"), []byte(removed), 0o644); err != nil {
		t.Fatal(err)
	}
	c := runner.Config{Base: "HEAD"}

	for name, tc := range map[string]struct {
		content string
		want    bool
	}{
		"the broken test":      {strings.Replace(tests, "test_fee_free_above_100() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n", "", 1), true},
		"a test it left alone": {strings.Replace(tests, "test_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\n", "", 1), false},
	} {
		t.Run(name, func(t *testing.T) {
			if got := endsRemoval(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "fee_test.toy", tc.content); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
