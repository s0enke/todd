package result

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
)

// listsHere is toy whose package listing notes "deps" in log and prints
// file of its dir; without that file it fails.
type listsHere struct {
	toy.Toy
	log, file string
}

func (k listsHere) DepsCommand() []string {
	return []string{"sh", "-c", `echo deps >> "$1"; cat "$2"`, "sh", k.log, k.file}
}

// A listing runs in its dir at the first call and never again (#1768): a
// check that needs no package links makes no tool run, one that needs them
// twice makes one. A failed listing is not tried again.
func TestListingRunsOnce(t *testing.T) {
	for _, c := range []struct {
		name, file, want string
		failed           bool
	}{
		{"listed", "here", "links", false},
		{"failed", "gone", "", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir, log := t.TempDir(), filepath.Join(t.TempDir(), "runs")
			if err := os.WriteFile(filepath.Join(dir, "here"), []byte("links"), 0o644); err != nil {
				t.Fatal(err)
			}

			list := listing(listsHere{log: log, file: c.file}, config(), dir)

			if got := runs(t, log); len(got) != 0 {
				t.Errorf("runs before the first call: %v, want none", got)
			}
			for range 2 {
				if stdout, err := list(); string(stdout) != c.want || (err != nil) != c.failed {
					t.Errorf("listed %q, %v; want %q, an error: %v", stdout, err, c.want, c.failed)
				}
			}
			if got := runs(t, log); len(got) != 1 {
				t.Errorf("runs after two calls: %v, want one", got)
			}
		})
	}
}
