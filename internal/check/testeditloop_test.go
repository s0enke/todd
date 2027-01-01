package check

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutants/mode"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// unreadOld cannot read the tests of a source that holds "# unread".
type unreadOld struct{ toy.Toy }

func (u unreadOld) Tests(src []byte) (map[string]string, error) {
	if strings.Contains(string(src), "# unread") {
		return nil, errors.New("no parse")
	}
	return u.Toy.Tests(src)
}

// A green test edit asks for the result before it (#1337). When todd cannot
// run the tests there, the check is a todd-error that says why. The file it
// cannot read is not the edited one: only the before-run reads it.
func TestCheckTestWithoutAResultBefore(t *testing.T) {
	root := greenAt(t, map[string]string{"calc.toy": sumCode, "calc_test.toy": sumTest, "other_test.toy": "# unread\ntest_other() {\n\t:\n}\n"})

	got := checkTest(runwire.Broker, runwire.Kept, git.Adapter{}, unreadOld{}, runner.LoadConfig(), root, "calc_test.toy", sumTest+"test_add_zero() {\n\t[ \"$(add 2 0)\" = 2 ]\n}\n")

	if want := "todd could not read the tests in other_test.toy (no parse)"; got.Verdict != "deny" || got.Cause != "todd-error" || got.Reason != want {
		t.Errorf("got %s %q (reason %q), want deny todd-error %q", got.Verdict, got.Cause, got.Reason, want)
	}
}

// A test edit that takes its tests back to the last green faces the tests
// changed since then before the cycle-end gate (#1187, #1337): the gate
// would allow the pinned mul, but test_sub in another file is weaker.
func TestCheckTestBackToLastGreenJudgesTheChangedTests(t *testing.T) {
	root := greenAt(t, map[string]string{"calc.toy": offAdd + offSub, "calc_test.toy": offTestAdd, "sub_test.toy": ". ./calc.toy\n" + offTestSub})
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), offAdd+offSub+"mul() {\n\techo $(($1 * $2))\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "mul_test.toy"), ". ./calc.toy\ntest_mul() {\n\t[ \"$(mul 2 3)\" = 6 ]\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "sub_test.toy"), ". ./calc.toy\ntest_sub() {\n\tsub 5 3 >/dev/null\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), strings.Replace(offTestAdd, "= 5 ]", "= 9 ]", 1))
	c := runner.LoadConfig()
	c.T0 = true         // an edit's check: it maps the last green
	c.Mutants = mode.On // whatever TODD_MUTANTS says here: the step needs mutants

	got := checkTest(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", offTestAdd)

	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %s %q (reason %q), want deny test-weakened", got.Verdict, got.Cause, got.Reason)
	}
}

// With mutants off nothing judges the tests changed since the last green
// (#2261): test_sub in another file is weaker, as in the test above, and the
// cycle-end gate allows the pinned mul.
func TestCheckTestBackToLastGreenMutantsOff(t *testing.T) {
	root := greenAt(t, map[string]string{"calc.toy": offAdd + offSub, "calc_test.toy": offTestAdd, "sub_test.toy": ". ./calc.toy\n" + offTestSub})
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), offAdd+offSub+"mul() {\n\techo $(($1 * $2))\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "mul_test.toy"), ". ./calc.toy\ntest_mul() {\n\t[ \"$(mul 2 3)\" = 6 ]\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "sub_test.toy"), ". ./calc.toy\ntest_sub() {\n\tsub 5 3 >/dev/null\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), strings.Replace(offTestAdd, "= 5 ]", "= 9 ]", 1))
	c := runner.LoadConfig()
	c.T0 = true // an edit's check: it maps the last green
	c.Mutants = mode.Off

	got := checkTest(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", offTestAdd)

	if got.Verdict != "allow" || got.Cause != "red" || got.After != "green" {
		t.Errorf("got %s %q after %q (reason %q), want allow red after green", got.Verdict, got.Cause, got.After, got.Reason)
	}
}
