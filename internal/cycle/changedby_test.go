package cycle

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
)

// listsNew is a VCS port whose .toddignore answer is new.toy; git answers
// its other questions.
type listsNew struct{ git.Adapter }

func (listsNew) IgnoredBy(string, string) map[string]bool { return map[string]bool{"new.toy": true} }

// Rev.ChangedBy asks the port it is given which files .toddignore lists
// (#1666).
func TestRevChangedByAsksThePort(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "x=1\n"})
	for _, name := range []string{"new.toy", "other.toy"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("y=1\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got := Rev("HEAD").ChangedBy(listsNew{}, root)

	slices.Sort(got)
	if want := []string{"other.toy"}; !slices.Equal(got, want) {
		t.Errorf("ChangedBy = %v, want %v (the port lists new.toy)", got, want)
	}
}
