package bracket

import (
	"errors"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// unreadable is a fake last green that can't read its files.
type unreadable struct{ record }

func (u unreadable) File(root, file string) ([]byte, error) { return u.FileBy(nil, root, file) }

func (unreadable) FileBy(vcs.VCS, string, string) ([]byte, error) {
	return nil, errors.New("record unreadable")
}

// A file of the tree before the call that todd can't read is a todd-error,
// never a file equal to the last green's (#1468: fail closed).
func TestJudgeCantReadTheTreeBefore(t *testing.T) {
	last := record{files: map[string]string{"a_test.go": "green"}}
	broken := func(string) ([]byte, error) { return nil, errors.New("tree unreadable") }

	got := Judge(git.Adapter{}, editsTest, last, "/p", fixture.IsGo, broken)

	if !strings.HasPrefix(got, "todd-error: ") || !strings.Contains(got, "tree unreadable") {
		t.Errorf("Judge = %q, want a todd-error naming the read", got)
	}
}

// A file of the last green that todd can't read is a todd-error too.
func TestJudgeCantReadTheLastGreen(t *testing.T) {
	before := tree(map[string]string{"a_test.go": "green"})

	got := Judge(git.Adapter{}, editsTest, unreadable{}, "/p", fixture.IsGo, before)

	if !strings.HasPrefix(got, "todd-error: ") || !strings.Contains(got, "record unreadable") {
		t.Errorf("Judge = %q, want a todd-error naming the read", got)
	}
}
