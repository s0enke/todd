package runner

import (
	"os"
	"testing"
)

// The clone of a stored answer is the absolute path of the root, so that "."
// in two clones is not the same clone (#2084).
func TestTheCloneOfARunIsAnAbsolutePath(t *testing.T) {
	t.Chdir(t.TempDir())
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	if got := (&OutcomeCache{Root: "."}).run(Config{}); got.Clone != dir || got.Root != "." {
		t.Errorf("clone %q of the root %q, want %q of .", got.Clone, got.Root, dir)
	}
}
