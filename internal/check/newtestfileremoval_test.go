package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// A removal's end after a green test edit added a test file is a
// todd-error, as the last green's map has nothing of that file's test
// (#1318). The way out: put the production code back, make a green
// production edit (its gate maps the tree with the new file), then remove
// again.
func TestGreenProductionEditClearsTheDenyOfANewTestFile(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const (
		guard     = "\tif [ \"$1\" -gt 100 ]; then\n\t\tf=0\n\tfi\n"
		fee       = "fee() {\n\tlocal f=$(($1 / 10))\n" + guard + "\techo $f\n}\nadd() {\n\techo $(($1 + $2))\n}\n"
		keptTest  = ". ./fee.toy\ntest_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\n"
		guardTest = "test_fee_free() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n"
		newTest   = ". ./fee.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	)
	root := fixture.Committed(t, map[string]string{"fee.toy": fee, "fee_test.toy": keptTest + guardTest})
	c := runner.LoadConfig()
	if _, problem := testrun.UnitsMap(runner.Maps(git.Adapter{}, toy.Toy{}, c), root, nil); problem != "" {
		t.Fatal(problem)
	}
	head, _ := covcache.Load(root)
	head.Tree.Environment = runner.MapEnvironment(toy.Toy{}, runner.WithRoot(c, root), root) // the checks'
	if err := covcache.Write(root, "last-green-map.json", head); err != nil { // the test edit below leaves it behind
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "add_test.toy"), newTest)
	last, _ := base.Next(toy.Toy{}, base.Record{}, map[string]string{"fee.toy": fee, "fee_test.toy": keptTest + guardTest, "add_test.toy": newTest}, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, last); err != nil {
		t.Fatal(err)
	}
	step := func(file, content string) {
		t.Helper()
		if v := Check(git.Adapter{}, toy.Toy{}, c, root, file, content); v.Verdict != "allow" {
			t.Fatalf("%s: got %s %q (reason %q), want allow", file, v.Verdict, v.Cause, v.Reason)
		}
		fixture.WriteFile(t, filepath.Join(root, file), content)
	}
	step("fee.toy", strings.Replace(fee, guard, "", 1))
	if v := Check(git.Adapter{}, toy.Toy{}, c, root, "fee_test.toy", keptTest); v.Cause != "todd-error" || !strings.Contains(v.Reason, "test_add") {
		t.Fatalf("the removal's end: got %s %q (reason %q), want a todd-error naming test_add", v.Verdict, v.Cause, v.Reason)
	}

	step("fee.toy", fee)
	swapped := strings.Replace(fee, "$1 + $2", "$2 + $1", 1)
	step("fee.toy", swapped)

	step("fee.toy", strings.Replace(swapped, guard, "", 1))
	step("fee_test.toy", keptTest)
}
