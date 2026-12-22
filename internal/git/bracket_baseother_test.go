package git

import (
	"os"
	"os/exec"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Two stores in one process (#1571, CI of #1568): while one store's WithBase
// runs, git add in another repo writes its objects into that repo, though
// the store holds the same blob, and the process env stays as it was.
func TestWithBaseLeavesAnotherReposGitAddItsObjects(t *testing.T) {
	const content = "package a\n// only in the store and in b\n"
	a := fixture.Committed(t, map[string]string{"a.go": "package a\n"})
	b := fixture.Committed(t, map[string]string{"a.go": "package a\n"})
	s := store(t, a)
	if err := s.Snapshot("call-1"); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFiles(t, a, map[string]string{"new.go": content})
	c, err := s.Compare("call-1", fixture.IsGo) // the store now holds the blob
	if err != nil {
		t.Fatal(err)
	}
	wasEnv, wasSet := os.LookupEnv("GIT_ALTERNATE_OBJECT_DIRECTORIES")
	var inEnv string
	var inSet bool

	err = s.WithBase(c.After, func(string) {
		inEnv, inSet = os.LookupEnv("GIT_ALTERNATE_OBJECT_DIRECTORIES")
		added := make(chan struct{})
		go func() { // another scenario's setup, at the same time
			defer close(added)
			fixture.WriteFiles(t, b, map[string]string{"new.go": content})
			fixture.Git(t, b, "add", "new.go")
		}()
		<-added
	})

	if err != nil {
		t.Fatal(err)
	}
	if inEnv != wasEnv || inSet != wasSet {
		t.Errorf("GIT_ALTERNATE_OBJECT_DIRECTORIES %q (set %v) inside f, want %q (set %v)", inEnv, inSet, wasEnv, wasSet)
	}
	if out, err := exec.Command("git", "-C", b, "write-tree").CombinedOutput(); err != nil {
		t.Errorf("b's index names an object b lacks: %v\n%s", err, out)
	}
}
