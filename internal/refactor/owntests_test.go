package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/before"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
)

// ownToy is toy whose named run fails each test while calc_test.toy holds
// a wrong expectation ("= 4"), sub.toy is not there, or calc.toy is the
// last green's ("v1"); it passes each otherwise.
type ownToy struct{ toy.Toy }

func (ownToy) NamedTestsCommand(_ time.Duration, names []string) []string {
	return append([]string{"sh", "-c", `for t; do if grep -q '= 4' calc_test.toy || [ ! -e sub.toy ] || grep -q v1 calc.toy; then echo "fail $t"; else echo "pass $t"; fi; done`, "sh"}, names...)
}

// OwnTestsFailed runs the cycle's own tests before the edit and with it at
// the last green's production: each production file changed since is put
// back, a new one removed, a test file left as it is (#1403). They must
// fail at both for the gate; a run that can't start is a problem.
func TestOwnTestsFailed(t *testing.T) {
	const (
		wrong = "test_sub() {\n\t[ \"$(sub 3 2)\" = 4 ]\n}\n"
		right = "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
		sub   = "sub() {\n\techo $(($1 - $2))\n}\n"
	)
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	for _, tc := range []struct {
		name      string
		last, now map[string]string
		stopped   bool
		want      string // the outcome's cause, "" for the gate
		problem   bool
	}{
		{"a new production file", map[string]string{"calc.toy": "v2\n", "calc_test.toy": ""}, map[string]string{"calc.toy": "v2\n", "calc_test.toy": wrong, "sub.toy": sub}, false, "", false},
		{"a changed production file", map[string]string{"calc.toy": "v1\n", "calc_test.toy": "", "sub.toy": sub}, map[string]string{"calc.toy": "v2\n", "calc_test.toy": wrong, "sub.toy": sub}, false, "", false},
		{"passes at the last green", map[string]string{"calc.toy": "v2\n", "calc_test.toy": "", "sub.toy": sub}, map[string]string{"calc.toy": "v2\n", "calc_test.toy": wrong, "sub.toy": sub}, false, "test-passes", false},
		{"a run that can't start", map[string]string{"calc.toy": "v2\n", "calc_test.toy": ""}, map[string]string{"calc.toy": "v2\n", "calc_test.toy": wrong, "sub.toy": sub}, true, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
			t.Setenv("TODD_EXEC", "")     // the tests run on the host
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
			if tc.stopped {
				done := make(chan struct{})
				close(done)
				c.Done = done
			}

			got := before.OwnTestsFailed(git.Adapter{}, ownToy{}, c, root, "calc_test.toy", right, []string{"test_sub"})

			if tc.problem {
				tc.want = "todd-error"
			}
			if got.Verdict.Cause != tc.want || (tc.want == "") != (got.Next == judge.OverImplementedGate) {
				t.Errorf("got %+v, want cause %q", got, tc.want)
			}
			now, _ := os.ReadDir(root)
			if len(now) == 0 || !maps.Equal(tc.now, readAll(t, root, tc.now)) {
				t.Errorf("the check changed the tree")
			}
		})
	}
}

// readAll reads the files of names under root.
func readAll(t *testing.T, root string, names map[string]string) map[string]string {
	t.Helper()
	got := map[string]string{}
	for f := range names {
		b, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			t.Fatal(err)
		}
		got[f] = string(b)
	}
	return got
}
