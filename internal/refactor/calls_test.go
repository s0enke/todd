package refactor

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// callsKnown is readsKnown that says what each test could call, as toy does.
type callsKnown struct{ readsKnown }

func (callsKnown) ParseTestCalls(dirs []string, stdout []byte) (map[string]map[string]map[lang.Function]bool, error) {
	return toy.Toy{}.ParseTestCalls(dirs, stdout)
}

const (
	callsSub   = "sub() {\n\tminus $1 $2\n}\n"
	callsTests = ". ./calc/calc.toy\n. ./lib/lib.toy\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
	callsMinus = "minus() {\n\techo $(($1 - $2))\n}\n"
	callsSpare = "spare() {\n\techo 1\n}\n"
)

// callsLines are the store lines of pass one of two checks by judge. The tree
// has the edit of the first when the second starts.
func callsLines(t *testing.T, root string, judge func(c runner.Config, check int) judge.Verdict) []string {
	t.Helper()
	c := headConfig()
	c.Cache, c.Metrics = t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	for check := range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: callsKnown{}, Root: root}
		if v := judge(c, check); v.Verdict != "allow" {
			t.Fatalf("got %s %q (%s), want allow", v.Verdict, v.Cause, v.Reason)
		}
	}
	// lib has no tests of its own, so its answers have the key of the tree.
	return slices.DeleteFunc(passOneLines(t, c.Metrics), func(line string) bool { return !strings.HasSuffix(line, " functions") })
}

// ownUserCache gives the test a user cache of its own.
func ownUserCache(t *testing.T) {
	t.Helper()
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
}

// The judging of the tests changed since the last green keys the answers of a
// package on the functions that its tests could call, on the tree with the edit
// (#2069): minus calls less only there.
func TestChangedTestsSinceKeepsAnswersOverAChangeThatTheTestsCouldNotCall(t *testing.T) {
	ownUserCache(t)
	lib := strings.Replace(callsMinus, "echo $(($1 - $2))", "less $1 $2", 1) + strings.Replace(callsMinus, "minus", "less", 1)
	files := map[string]string{"calc/calc.toy": callsSub, "calc/calc_test.toy": callsTests, "lib/lib.toy": callsMinus + callsSpare}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		hash := covermap.FileHash([]byte(s))
		record.Files[f], record.Contents[hash] = hash, s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc/calc_test.toy"), strings.Replace(callsTests, "= 1 ]", "= 1 ] && [ \"$(sub 5 2)\" = 3 ]", 1))

	lines := callsLines(t, root, func(c runner.Config, check int) judge.Verdict {
		edit := lib + []string{callsSpare, strings.Replace(callsSpare, "1", "2", 1)}[check]
		v := ChangedTestsSince(runwire.Broker, runwire.Kept, git.Adapter{}, callsKnown{}, c, root, "lib/lib.toy", edit)
		fixture.WriteFile(t, filepath.Join(root, "lib/lib.toy"), edit)
		return v
	})

	if want := []string{"store miss functions", "store hit functions"}; !slices.Equal(lines, want) {
		t.Errorf("lines %v, want %v", lines, want)
	}
}

// So does pass one of an edit of a test-only package (#2069).
func TestOfTestOnlyPackageKeepsAnswersOverAChangeThatTheTestsCouldNotCall(t *testing.T) {
	ownUserCache(t)
	e2e := strings.Replace(callsTests, "test_sub", "test_e2e", 1)
	root := fixture.Committed(t, map[string]string{
		"calc/calc.toy":      callsSub,
		"calc/calc_test.toy": callsTests,
		"lib/lib.toy":        callsMinus + callsSpare,
		"e2e/e2e_test.toy":   e2e,
	})

	lines := callsLines(t, root, func(c runner.Config, _ int) judge.Verdict {
		v := TestRefactorCheck(runwire.Broker, git.Adapter{}, callsKnown{}, c, root, "e2e/e2e_test.toy", strings.Replace(e2e, "sub 3 2)\" = 1", "sub 4 2)\" = 2", 1))
		fixture.WriteFile(t, filepath.Join(root, "lib/lib.toy"), callsMinus+strings.Replace(callsSpare, "1", "2", 1))
		return v
	})

	if want := []string{"store miss functions", "store hit functions"}; !slices.Equal(lines, want) {
		t.Errorf("lines %v, want %v", lines, want)
	}
}
