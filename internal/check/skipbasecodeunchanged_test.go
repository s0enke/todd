package check

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A test file edited since the skip base by a comment line alone changes
// no test (Q85): its test that passed there and fails now is broken by the
// production edit (#1542).
func TestSkipBaseJudgesATestOfACodeUnchangedFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": test,
	})
	if err := base.Skipped(toy.Toy{}, root); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"calc.toy":      subtracts["calc.toy"],
		"calc_test.toy": "# note\n" + test,
	}

	v, ok := brokenSinceSkipBase(toy.Toy{}, skipBaseConfig(), root, files, addFails)

	if !ok || v.Cause != "breaks-passing-test" || !strings.HasPrefix(v.Reason, "test_add passed before") {
		t.Errorf("got %+v, %v; want test_add broken", v, ok)
	}
}
