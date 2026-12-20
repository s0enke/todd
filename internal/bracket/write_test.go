package bracket

import (
	"github.com/s0enke/todd/internal/vcs"
	"testing"
)

// A call that adds or changes exactly one code file is a Write of it
// (#1545); several files, a deletion or none are not.
func TestCallWrite(t *testing.T) {
	for name, tc := range map[string]struct {
		changes []vcs.Change
		ok      bool
	}{
		"one modified": {[]vcs.Change{{Path: "a.go", Status: vcs.Modified}}, true},
		"one added":    {[]vcs.Change{{Path: "a.go", Status: vcs.Added}}, true},
		"one deleted":  {[]vcs.Change{{Path: "a.go", Status: vcs.Deleted}}, false},
		"one typed":    {[]vcs.Change{{Path: "a.go", Status: "T"}}, false},
		"two":          {[]vcs.Change{{Path: "a.go", Status: vcs.Modified}, {Path: "b.go", Status: vcs.Added}}, false},
		"none":         {nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := vcs.Call{Changes: tc.changes}.Write()

			if ok != tc.ok || ok && got != tc.changes[0] {
				t.Errorf("Write() = %v, %v; want %v", got, ok, tc.ok)
			}
		})
	}
}
