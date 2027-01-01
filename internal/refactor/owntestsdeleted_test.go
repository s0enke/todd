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
	"github.com/s0enke/todd/internal/lang/toy"
)

// deletedToy is toy whose named run does not build while calc_test.toy
// names a missing function or sub.toy is not there, and fails each test
// while calc_test.toy holds a wrong expectation ("= 4").
type deletedToy struct{ toy.Toy }

func (deletedToy) NamedTestsCommand(_ time.Duration, names []string) []string {
	return append([]string{"sh", "-c", `if grep -q missing calc_test.toy || [ ! -e sub.toy ]; then echo "build-failed calc_test.toy"; exit; fi; for t; do if grep -q '= 4' calc_test.toy; then echo "fail $t"; else echo "pass $t"; fi; done`, "sh"}, names...)
}

// A cycle test the edit deletes is still in the file the run before the
// edit reads, so broken code there may be its own, not the touched test's
// (#1403, roborev 1534, 1537 F1).
func TestOwnTestsFailedTestDeletedBeside(t *testing.T) {
	const (
		wrong   = "test_sub() {\n\t[ \"$(sub 3 2)\" = 4 ]\n}\n"
		right   = "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
		missing = "test_missing() {\n\tmissing\n}\n"
		sub     = "sub() {\n\techo $(($1 - $2))\n}\n"
	)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	t.Setenv("TODD_EXEC", "")     // the tests run on the host
	root := fixture.Committed(t, map[string]string{"calc_test.toy": missing + wrong, "sub.toy": sub})
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	sum := sha256.Sum256([]byte(""))
	record.Files["calc_test.toy"], record.Contents[hex.EncodeToString(sum[:])] = hex.EncodeToString(sum[:]), ""
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	c := headConfig()
	c.T0 = true // the record is the last green

	got := before.OwnTestsFailed(git.Adapter{}, deletedToy{}, c, root, "calc_test.toy", right, []string{"test_sub"})

	if got.Verdict.Cause != "test-passes" {
		t.Errorf("got %+v, want test-passes", got)
	}
}

// goneToy is toy whose named run does not build while other_test.toy names
// gone and gone.toy is not there, and fails each test while calc.toy is the
// last green's ("v1") or calc_test.toy holds a wrong expectation ("= 4").
type goneToy struct{ toy.Toy }

func (goneToy) NamedTestsCommand(_ time.Duration, names []string) []string {
	return append([]string{"sh", "-c", `if [ ! -e gone.toy ] && grep -q gone other_test.toy; then echo "build-failed other_test.toy"; exit; fi; for t; do if grep -q v1 calc.toy || grep -q '= 4' calc_test.toy; then echo "fail $t"; else echo "pass $t"; fi; done`, "sh"}, names...)
}

// Another test file changed since the last green may break only the run
// before the edit, here by calling code the cycle removed (#1403).
func TestOwnTestsFailedOtherTestBreaksTheRunBefore(t *testing.T) {
	const (
		wrong = "test_sub() {\n\t[ \"$(sub 3 2)\" = 4 ]\n}\n"
		right = "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
		other = "test_other() {\n\tgone\n}\n"
	)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	t.Setenv("TODD_EXEC", "")     // the tests run on the host
	root := fixture.Committed(t, map[string]string{"calc.toy": "v2\n", "calc_test.toy": wrong, "other_test.toy": other})
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range map[string]string{"calc.toy": "v1\n", "gone.toy": "gone() {\n\t:\n}\n", "calc_test.toy": "", "other_test.toy": ""} {
		sum := sha256.Sum256([]byte(s))
		h := hex.EncodeToString(sum[:])
		record.Files[f], record.Contents[h] = h, s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	c := headConfig()
	c.T0 = true // the record is the last green

	got := before.OwnTestsFailed(git.Adapter{}, goneToy{}, c, root, "calc_test.toy", right, []string{"test_sub"})

	if got.Verdict.Cause != "test-passes" {
		t.Errorf("got %+v, want test-passes", got)
	}
}
