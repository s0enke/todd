package todd_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// toyFixture is a temp git repo with a toy project of files, committed.
func toyFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{
		{"init", "-q"},
		{"add", "."},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "fixture"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return dir
}

// toyCheck runs `todd check` in-process on the toy adapter, with its own
// config from env, and returns the verdict as JSON.
func toyCheck(t *testing.T, root, file, content string, env []string) string {
	t.Helper()
	c := runner.ConfigFrom(append([]string{"TODD_TEST_TIMEOUT=2s"}, env...))
	b, err := json.Marshal(check.Check(base.MapsFor, base.Kept, gitAdapter, toy.Toy{}, c, root, file, content))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

const toyCalc = "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo 7\n}\n"
const toyCalcTest = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 5 3)\" = 2 ]\n}\n"
const toyCalcGreen = "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"

// A production edit's mutants run only the tests that ran their code, per
// the coverage map after the edit (#496): test_sub, not test_add. The exec
// prefix logs the tests each mutation run gets.
func TestOverImplementedMutantsRunOnlyTheTestsThatRanTheirCode(t *testing.T) {
	t.Parallel()
	dir := toyFixture(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyCalcTest})
	log := filepath.Join(t.TempDir(), "mutated.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\n[ \"$7\" = .todd-toy-mutation ] && echo \"tests=$6\" >> "+log+"\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}

	stdout := toyCheck(t, dir, "calc.toy", toyCalcGreen, []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix})

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || got.Verdict != "allow" {
		t.Fatalf("stdout %q (%v), want allow", stdout, err)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if runs := string(b); runs == "" || strings.Count(runs, "\n") != strings.Count(runs, "tests=test_sub\n") {
		t.Errorf("mutation runs %q: want each with only test_sub", runs)
	}
}

// The same production edit to green checked twice (#350): the second
// check takes each mutation-tool call's stored report, so the tool does
// not run, and gives the same verdict.
func TestProdEditTwiceReusesMutationReports(t *testing.T) {
	t.Parallel()
	dir := toyFixture(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyCalcTest})
	path := filepath.Join(t.TempDir(), "marks")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\n[ \"$7\" = .todd-toy-mutation ] && echo >> \""+path+"\"\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_MUTATION_TIMEOUT=60s", "TODD_EXEC=" + prefix, "TODD_CACHE=" + t.TempDir()}

	first := toyCheck(t, dir, "calc.toy", toyCalcGreen, env)
	ran := marks(t, path)
	if ran == 0 {
		t.Fatalf("first check %s: no mutation-tool run", first)
	}
	second := toyCheck(t, dir, "calc.toy", toyCalcGreen, env)

	if second != first {
		t.Errorf("second check %s, want the first's %s", second, first)
	}
	if n := marks(t, path) - ran; n != 0 {
		t.Errorf("second check: %d mutation-tool runs (first: %d), want none", n, ran)
	}
}
