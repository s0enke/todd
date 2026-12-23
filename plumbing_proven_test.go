package todd_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// provenLine is a log line of the choice of the affected tests or of the
// run that follows it.
type provenLine struct {
	Msg, Gate, Picked string
	LastGreen         int `json:"last_green"`
	Proven            []int
	Asked             int
	Saved             bool
}

// provenLines takes the log at path, and removes it for the next check.
func provenLines(t *testing.T, path string) (lines []provenLine) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	for text := range strings.Lines(string(b)) {
		var l provenLine
		if err := json.Unmarshal([]byte(text), &struct{ Msg *string }{&l.Msg}); err != nil {
			t.Fatal(err)
		}
		if l.Msg != "affected choice" && l.Msg != "proven map" {
			continue
		}
		if err := json.Unmarshal([]byte(text), &l); err != nil {
			t.Fatal(err)
		}
		lines = append(lines, l)
	}
	return lines
}

// A production edit that changes the code of every test and breaks one is
// denied (#1768). The next check is of the tree that run was of: a retry
// that changes only the broken function asks for that function's test, and
// the same edit again for the failed test, each with the verdict of a check
// against the last green.
func TestRetryOfAWideEditAsksOnlyForWhatItCanChange(t *testing.T) {
	t.Parallel()
	const calc = "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\nmul() {\n\techo $(($1 * $2))\n}\n"
	const calcTest = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 5 3)\" = 2 ]\n}\ntest_mul() {\n\t[ \"$(mul 2 3)\" = 6 ]\n}\n"
	const wide = "add() {\n\techo $(($2 + $1))\n}\nsub() {\n\techo $((0 - $2 + $1))\n}\nmul() {\n\techo $(($2 + $1))\n}\n"
	fixed := strings.Replace(wide, "mul() {\n\techo $(($2 + $1))", "mul() {\n\techo $(($2 * $1))", 1)
	for _, c := range []struct{ name, retry, verdict, cause string }{
		{"the retry mends the broken function", fixed, "allow", "refactor"},
		{"the same edit again", wide, "deny", "refactor-breaks-tests"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := toyFixture(t, map[string]string{"calc.toy": calc, "calc_test.toy": calcTest})
			log := filepath.Join(t.TempDir(), "metrics")
			env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_MUTATION_TIMEOUT=60s", "TODD_METRICS=" + log}
			check := func(content, verdict, cause string, want ...provenLine) {
				t.Helper()
				stdout := toyCheck(t, dir, "calc.toy", content, env)
				var got struct{ Verdict, Cause string }
				if err := json.Unmarshal([]byte(stdout), &got); err != nil || got.Verdict != verdict || got.Cause != cause {
					t.Errorf("stdout %q (%v), want %s %s", stdout, err, verdict, cause)
				}
				if lines := provenLines(t, log); !reflect.DeepEqual(lines, want) {
					t.Errorf("log %+v, want %+v", lines, want)
				}
			}

			check(wide, "deny", "refactor-breaks-tests",
				provenLine{Msg: "affected choice", Gate: "open", Picked: "last-green", LastGreen: 3, Proven: []int{}},
				provenLine{Msg: "proven map", Gate: "open", Asked: 3, Saved: true})
			check(c.retry, c.verdict, c.cause,
				provenLine{Msg: "affected choice", Gate: "open", Picked: "proven", LastGreen: 3, Proven: []int{1}},
				provenLine{Msg: "proven map", Gate: "open", Asked: 1, Saved: true})
		})
	}
}
