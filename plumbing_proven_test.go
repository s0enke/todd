package todd_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
)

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
			check := func(content, verdict, cause string, choice domainevent.AffectedUnitsChosen, decided domainevent.ProvenMapDecided) {
				t.Helper()
				got, heard := toyCheckHeard(t, dir, "calc.toy", content)
				if got.Verdict != verdict || got.Cause != cause {
					t.Errorf("got %s %q (%s), want %s %s", got.Verdict, got.Cause, got.Reason, verdict, cause)
				}
				var choices []domainevent.AffectedUnitsChosen
				for _, e := range eventsOf[domainevent.AffectedUnitsChosen](heard) {
					choices = append(choices, domainevent.AffectedUnitsChosen{Gate: e.Gate, Picked: e.Picked, LastGreen: e.LastGreen, Proven: e.Proven})
				}
				if want := []domainevent.AffectedUnitsChosen{choice}; !reflect.DeepEqual(choices, want) {
					t.Errorf("choices %+v, want %+v", choices, want)
				}
				var maps []domainevent.ProvenMapDecided
				for _, e := range eventsOf[domainevent.ProvenMapDecided](heard) {
					maps = append(maps, domainevent.ProvenMapDecided{Gate: e.Gate, Asked: e.Asked, Saved: e.Saved})
				}
				if want := []domainevent.ProvenMapDecided{decided}; !reflect.DeepEqual(maps, want) {
					t.Errorf("proven maps %+v, want %+v", maps, want)
				}
			}

			check(wide, "deny", "refactor-breaks-tests",
				domainevent.AffectedUnitsChosen{Gate: "open", Picked: "last-green", LastGreen: 3, Proven: []int{}},
				domainevent.ProvenMapDecided{Gate: "open", Asked: 3, Saved: true})
			check(c.retry, c.verdict, c.cause,
				domainevent.AffectedUnitsChosen{Gate: "open", Picked: "proven", LastGreen: 3, Proven: []int{1}},
				domainevent.ProvenMapDecided{Gate: "open", Asked: 1, Saved: true})
		})
	}
}
