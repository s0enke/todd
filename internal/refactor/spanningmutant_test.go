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
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/result"
)

// spanningElse is toy, whose survivor on sign.toy's else line also removes
// the line after it, as a mutant of several lines does.
type spanningElse struct{ toy.Toy }

func (s spanningElse) ParseSurvivors(report []byte) ([]lang.Mutant, error) {
	ms, err := s.Toy.ParseSurvivors(report)
	for i, m := range ms {
		if filepath.Base(m.File) == "sign.toy" && m.Line == 4 {
			ms[i].Diff = "@@ -4 +4 @@\n-\telse\n-\t\t echo pos\n+:\n"
		}
	}
	return ms, err
}

// A mutant starting on a line the cycle left alone but spanning one it
// changed is no mutant of the gate's, which goes by a mutant's line: it
// can't move back, a todd-error (Q101, #1194).
func TestOfGatedDeniesMutantFromKeptLineSpanningChangedLine(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const sign = "sign() {\n\tif [ $1 -lt 0 ]; then\n\t\techo neg\n\telse\n\t\techo pos\n\tfi\n}\n"
	const keep = "keep() {\n\techo kept\n}\n"
	const a = ". ./keep.toy\ntest_other() {\n\t[ \"$(keep)\" = kept ]\n}\n"
	const b = ". ./sign.toy\ntest_sign() {\n\t[ \"$(sign 1)\" = pos ]\n}\n"
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"sign.toy": sign, "keep.toy": keep, "a_test.toy": a, "b_test.toy": b}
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
	if err := Kept.SaveHead(root, covermap.Cache{
		Tree: covermap.Tree{
			Files: map[string]string{"sign.toy": hash(sign), "keep.toy": hash(keep), "a_test.toy": hash(a), "b_test.toy": hash(b)},
			Tests: map[string]covermap.TestFile{"b_test.toy": {Tests: tests}},
		},
		Map: lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
			{Package: ".", Test: "test_other", Ran: []lang.Block{{File: "keep.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_sign", Ran: []lang.Block{{File: "sign.toy", From: 2, To: 2}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	// Amber: the line after else reindented, a_test.toy broken, and
	// test_sign weakened to only call sign(), so the mutant removing else
	// survives.
	fixture.WriteFile(t, filepath.Join(root, "sign.toy"), strings.Replace(sign, "\t\techo pos\n", "\t\t echo pos\n", 1))
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), strings.Replace(a, "= kept ]", "= lost ]", 1))
	fixture.WriteFile(t, filepath.Join(root, "b_test.toy"), strings.Replace(b, "[ \"$(sign 1)\" = pos ]", "sign 1 >/dev/null", 1))
	gate := func() judge.Verdict { return judge.Allowed("refactor", judge.State{Result: lang.Green}) }

	got := OfGated(result.Kept, mutation.Kept, Kept, git.Adapter{}, spanningElse{}, headConfig(), root, "a_test.toy", a, judge.State{Result: lang.Green, TestsBackToLastGreen: true}, gate)

	if got.Cause != "todd-error" || !strings.Contains(got.Reason, "sign.toy:4") || !strings.Contains(got.Reason, "a line changed since the last green") {
		t.Errorf("got %+v, want a todd-error naming sign.toy:4 and the changed line it spans", got)
	}
}
