package cycle

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	gitpkg "github.com/s0enke/todd/internal/git"
)

// Listed is ChangedBy that says whether git could list them (#562, roborev
// 466): a diff that fails is no empty change.
func TestRevListed(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	dir := fixture.Committed(t, map[string]string{"calc.toy": "a\n"})
	if err := os.WriteFile(filepath.Join(dir, "calc.toy"), []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if names, ok := Rev("HEAD").Listed(gitpkg.Adapter{}, dir); !ok || !slices.Equal(names, []string{"calc.toy"}) {
		t.Errorf("got %v, %v; want [calc.toy], true", names, ok)
	}

	bin := t.TempDir() // a git whose diff fails
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\nif [ \"$1\" = diff ]; then exit 128; fi\nexec "+git+" \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if _, ok := Rev("HEAD").Listed(gitpkg.Adapter{}, dir); ok {
		t.Error("a diff that fails: want not ok")
	}
}
