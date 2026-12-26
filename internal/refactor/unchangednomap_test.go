package refactor

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// Before the first last green nothing is mapped first (#1868): without a
// map, a test changed since the base cannot be judged against it, so the
// edit is a todd-error, not left to the gate (#1187, Q101). An edit that
// changes no test of the base, only adds one, has nothing to judge there
// and goes to the gate.
func TestOfGatedWithoutLastGreenMap(t *testing.T) {
	const round = "round() {\n\techo $((($1 + 5) / 10 * 10))\n}\n"
	const test = ". ./round.toy\ntest_round() {\n\t[ \"$(round 14)\" = 10 ]\n}\ntest_other() {\n\t[ \"$(round 25)\" = 30 ]\n}\n"
	weakened := strings.Replace(test, "[ \"$(round 14)\" = 10 ]", "round 14", 1) // in amber, and left alone by the edit
	added := test + "test_up() {\n\t[ \"$(round 15)\" = 20 ]\n}\n"
	for _, row := range []struct {
		name, disk, content, want string
	}{
		{"changed", strings.Replace(weakened, "= 30 ]", "= 99 ]", 1), weakened, "todd-error"},
		{"added", strings.Replace(added, "test_round() {\n", "test_round() {\n\treturn 1\n", 1), added, "over-implemented"},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"round.toy": round, "round_test.toy": test})       // no record and no map
			fixture.WriteFile(t, filepath.Join(root, "round.toy"), round+"half() {\n\techo $(($1 / 2))\n}\n") // production changed since the base
			fixture.WriteFile(t, filepath.Join(root, "round_test.toy"), row.disk)                             // a red tree before the edit
			gate := func() judge.Verdict { return judge.Denied("over-implemented", "the gate ran") }

			got := OfGated(git.Adapter{}, toy.Toy{}, headConfig(), root, "round_test.toy", row.content, judge.State{Result: lang.Green, TestsBackToLastGreen: true}, gate)

			if got.Cause != row.want {
				t.Errorf("got %+v, want %s", got, row.want)
			}
		})
	}
}
