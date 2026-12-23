package todd_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The check after a wide denied edit runs only what its own edit asks for,
// the coverage map refresh included (#1769, Q140): the refresh starts from
// the denied edit's proven map where the nearest kept map leaves every test
// stale.
func TestRetryOfAWideEditRefreshesTheMapFromTheProvenOne(t *testing.T) {
	t.Parallel()
	const calc = "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\nmul() {\n\techo $(($1 * $2))\n}\n"
	const calcTest = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 5 3)\" = 2 ]\n}\ntest_mul() {\n\t[ \"$(mul 2 3)\" = 6 ]\n}\n"
	const wide = "add() {\n\techo $(($2 + $1))\n}\nsub() {\n\techo $((0 - $2 + $1))\n}\nmul() {\n\techo $(($2 + $1))\n}\n"
	fixed := strings.Replace(wide, "mul() {\n\techo $(($2 + $1))", "mul() {\n\techo $(($2 * $1))", 1)
	dir := toyFixture(t, map[string]string{"calc.toy": calc, "calc_test.toy": calcTest})
	log := filepath.Join(t.TempDir(), "metrics")
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_MUTATION_TIMEOUT=60s", "TODD_METRICS=" + log}
	toyCheck(t, dir, "calc.toy", wide, env)
	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}

	stdout := toyCheck(t, dir, "calc.toy", fixed, env)

	var got struct{ Verdict, Cause string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("stdout %q (%v), want allow refactor", stdout, err)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	var picked []string
	var units []int
	for text := range strings.Lines(string(b)) {
		var msg struct{ Msg string }
		if err := json.Unmarshal([]byte(text), &msg); err != nil {
			t.Fatal(err)
		}
		var line struct {
			Picked string
			Units  int
		}
		if msg.Msg != "map refresh" && msg.Msg != "coverage map" {
			continue
		}
		if err := json.Unmarshal([]byte(text), &line); err != nil {
			t.Fatal(err)
		}
		if msg.Msg == "map refresh" {
			picked = append(picked, line.Picked)
		} else {
			units = append(units, line.Units)
		}
	}
	if !slices.Equal(picked, []string{"proven"}) || !slices.Equal(units, []int{1}) {
		t.Errorf("the refresh picked %q, coverage runs of %v units; want proven and one run of 1", picked, units)
	}
}
