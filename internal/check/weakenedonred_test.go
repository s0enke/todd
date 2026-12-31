package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

const strongAdd = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"

// listings counts the mutation tool's listing runs (toy's MutantList) in
// the metrics file.
func listings(t *testing.T, metrics string) int {
	t.Helper()
	list, _ := toy.Toy{}.MutantList(".", nil)
	f, err := os.Open(metrics)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	n := 0
	for d := json.NewDecoder(f); d.More(); {
		var line struct {
			Msg  string
			Argv []string
		}
		if err := d.Decode(&line); err != nil {
			t.Fatal(err)
		}
		if line.Msg == "tool run" && len(line.Argv) >= len(list) && slices.Equal(line.Argv[:len(list)], list) {
			n++
		}
	}
	return n
}

// A test edit after which the tests pass is judged as a refactor step only:
// the search for weakened tests (Q71), which lists the mutants of what the
// changed tests ran, is for an edit after which they are red.
func TestTestEditGreenListsNoMutants(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": strongAdd,
	})
	c := runner.LoadConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", strings.Replace(strongAdd, "= 5 ]", "-eq 5 ]", 1))

	if n := listings(t, c.Metrics); got.Verdict != "allow" || got.Cause != "refactor" || n != 0 {
		t.Errorf("got %+v and %d mutant listings, want allow refactor and none", got, n)
	}
}

// A weakened edit that loses more than one mutant names the first confirmed
// alone and lists the other candidates as likely also lost (Q89, #549): the
// deny confirms calc.toy:2 and still points at calc.toy:3.
func TestTestEditRedLosingManyMutantsNamesCandidates(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	red := "test_red() {\n\tfalse\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\tx=$(($1 + $2))\n\techo $x\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "calc_test.toy", ". ./calc.toy\ntest_add() {\n\tadd 2 3 >/dev/null\n}\n"+red)

	if got.Verdict != "deny" || got.Cause != "test-weakened" || !strings.Contains(got.Reason, "likely also calc.toy:3") {
		t.Errorf("got %+v, want deny test-weakened naming calc.toy:3 as likely also lost", got)
	}
}

// A test edit after which the tests are red that loses one mutant (test_add
// no longer checks add) is denied as weakened.
func TestTestEditRedLosingOneMutantDenied(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	red := "test_red() {\n\tfalse\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": strongAdd,
	})

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "calc_test.toy", ". ./calc.toy\ntest_add() {\n\tadd 2 3 >/dev/null\n}\n"+red)

	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %+v, want deny test-weakened", got)
	}
}
