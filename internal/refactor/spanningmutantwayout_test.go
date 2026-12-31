package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// The way out the #1194 todd-error names (Q135, #1643): with a passing test
// that detects the mutant of the kept line, the same edit as in
// TestOfGatedDeniesMutantFromKeptLineSpanningChangedLine gets no todd-error
// and its verdict is the gate's.
func TestOfGatedWithTestDetectingSpanningMutantGoesToGate(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	const sign = "sign() {\n\tif [ $1 -lt 0 ]; then\n\t\techo neg\n\telse\n\t\techo pos\n\tfi\n}\n"
	const keep = "keep() {\n\techo kept\n}\n"
	const a = ". ./keep.toy\ntest_other() {\n\t[ \"$(keep)\" = kept ]\n}\n"
	const b = ". ./sign.toy\ntest_sign() {\n\t[ \"$(sign 1)\" = pos ]\n}\n"
	const c = ". ./sign.toy\ntest_pos() {\n\t[ \"$(sign 2)\" = pos ]\n}\n" // detects the mutant removing else
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"sign.toy": sign, "keep.toy": keep, "a_test.toy": a, "b_test.toy": b, "c_test.toy": c}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	tests, err := toy.Toy{}.Tests([]byte(b))
	if err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{
			Files: map[string]string{"sign.toy": hash(sign), "keep.toy": hash(keep), "a_test.toy": hash(a), "b_test.toy": hash(b), "c_test.toy": hash(c)},
			Tests: map[string]covermap.TestFile{"b_test.toy": {Tests: tests}},
		},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_other", Ran: []lang.Block{{File: "keep.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_sign", Ran: []lang.Block{{File: "sign.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_pos", Ran: []lang.Block{{File: "sign.toy", From: 2, To: 5}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	// The amber steps of the deny-side test; c_test.toy stays as it was.
	fixture.WriteFile(t, filepath.Join(root, "sign.toy"), strings.Replace(sign, "\t\techo pos\n", "\t\t echo pos\n", 1))
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), strings.Replace(a, "= kept ]", "= lost ]", 1))
	fixture.WriteFile(t, filepath.Join(root, "b_test.toy"), strings.Replace(b, "[ \"$(sign 1)\" = pos ]", "sign 1 >/dev/null", 1))
	gated := judge.Allowed("refactor", judge.State{Result: lang.Green})
	ran := false
	gate := func() judge.Verdict { ran = true; return gated }

	got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, spanningElse{}, headConfig(), root, "a_test.toy", a, judge.State{Result: lang.Green, TestsBackToLastGreen: true}, gate)

	if got.Cause == "todd-error" || !ran || got.Cause != gated.Cause {
		t.Errorf("got %+v (gate ran: %v), want the gate's verdict %+v and no todd-error", got, ran, gated)
	}
}
