package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/before"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
)

// othersToy is toy whose named run does not build while sub.toy is not
// there and fails each test while calc_test.toy holds a wrong expectation
// ("= 4"); it passes each otherwise.
type othersToy struct{ toy.Toy }

func (othersToy) NamedTestsCommand(_ time.Duration, names []string) []string {
	return append([]string{"sh", "-c", `[ -e sub.toy ] || { echo "build-failed calc.toy"; exit; }; for t; do if grep -q '= 4' calc_test.toy; then echo "fail $t"; else echo "pass $t"; fi; done`, "sh"}, names...)
}

// Broken code at the last green is the touched test's red step only when no
// other test changed since the last green, in another test file or in the
// edited one; a test file that does not parse counts as changed (#1403,
// roborev 1510 F1).
func TestOwnTestsFailedOtherTestsChanged(t *testing.T) {
	const (
		wrong   = "test_sub() {\n\t[ \"$(sub 3 2)\" = 4 ]\n}\n"
		right   = "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
		add     = "test_add() {\n\t[ 1 = 1 ]\n}\n"
		addMore = "test_add() {\n\t[ 2 = 2 ]\n}\n"
		sub     = "sub() {\n\techo $(($1 - $2))\n}\n"
	)
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	for _, tc := range []struct {
		name      string
		last, now map[string]string
		content   string
		want      string // the outcome's cause, "" for the gate
	}{
		{"no other test changed", map[string]string{"calc_test.toy": add, "other_test.toy": add}, map[string]string{"calc_test.toy": add + wrong, "other_test.toy": add}, add + right, ""},
		{"a doc changed", map[string]string{"calc_test.toy": "", "README.md": "a\n"}, map[string]string{"calc_test.toy": wrong, "README.md": "b\n"}, right, ""},
		{"another test file changed", map[string]string{"calc_test.toy": "", "other_test.toy": add}, map[string]string{"calc_test.toy": wrong, "other_test.toy": addMore}, right, "test-passes"},
		{"another test file added", map[string]string{"calc_test.toy": ""}, map[string]string{"calc_test.toy": wrong, "other_test.toy": add}, right, "test-passes"},
		{"another test in the edited file changed", map[string]string{"calc_test.toy": add}, map[string]string{"calc_test.toy": addMore + wrong}, addMore + right, "test-passes"},
		{"the edit does not parse", map[string]string{"calc_test.toy": ""}, map[string]string{"calc_test.toy": wrong}, right + "test_x() {\n", "test-passes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
			t.Setenv("TODD_EXEC", "")     // the tests run on the host
			tc.now["sub.toy"] = sub
			root := fixture.Committed(t, tc.now)
			record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
			for f, s := range tc.last {
				record.Files[f], record.Contents[hash(s)] = hash(s), s
			}
			if err := base.Save(root, record); err != nil {
				t.Fatal(err)
			}
			c := headConfig()
			c.T0 = true // the record is the last green

			got := before.OwnTestsFailed(git.Adapter{}, othersToy{}, c, root, "calc_test.toy", tc.content, []string{"test_sub"})

			if got.Verdict.Cause != tc.want || (tc.want == "") != (got.Next == judge.OverImplementedGate) {
				t.Errorf("got %+v, want cause %q", got, tc.want)
			}
		})
	}
}
