package bracket

import (
	"os"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Redo makes a put-back call's paths what the call left (#1545): a
// changed file's content and an added file come back, with their mode.
func TestRedoBringsBackTheCallsChanges(t *testing.T) {
	dir := fixture.Committed(t, map[string]string{"a.go": "package a\n"})
	s := store(t, dir)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFiles(t, dir, map[string]string{"a.go": "package a\n\n// by bash\n", "added.go": "package a\n"})
	if err := os.Chmod(dir+"/added.go", 0o755); err != nil {
		t.Fatal(err)
	}
	c, err := s.Compare("call-1", fixture.IsGo)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PutBack(c); err != nil {
		t.Fatal(err)
	}

	if err := s.Redo(c); err != nil {
		t.Fatal(err)
	}

	for name, want := range map[string]string{"a.go": "package a\n\n// by bash\n", "added.go": "package a\n"} {
		if got := read(t, dir, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if info, err := os.Stat(dir + "/added.go"); err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Errorf("added.go: %v, %v; want it executable, as the call left it", info, err)
	}
}
