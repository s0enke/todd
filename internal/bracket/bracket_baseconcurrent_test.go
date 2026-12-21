package bracket

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
)

// Two WithBase calls in one process at once (the corpus runs scenarios in
// parallel): each f sees its own store's objects as git's alternates for
// as long as it runs, also once the other call is done (#1545, CI of #1568).
func TestWithBaseCallsAtOnceKeepEachOnesAlternates(t *testing.T) {
	type call struct {
		s      git.Store
		before string
	}
	newCall := func() call {
		dir := fixture.Committed(t, map[string]string{"a.go": "package a\n"})
		s := store(t, dir)
		if err := s.Snapshot("call-1"); err != nil {
			t.Fatal(err)
		}
		c, err := s.Compare("call-1", fixture.IsGo)
		if err != nil {
			t.Fatal(err)
		}
		return call{s, c.Before}
	}
	a, b := newCall(), newCall()
	t.Setenv("GIT_ALTERNATE_OBJECT_DIRECTORIES", "")
	_ = os.Unsetenv("GIT_ALTERNATE_OBJECT_DIRECTORIES")

	aIn, release, aDone, bIn, bDone := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
	var bSaw string
	var aErr error
	go func() {
		defer close(aDone)
		aErr = a.s.WithBase(a.before, func(string) { close(aIn); <-release })
	}()
	select {
	case <-aIn:
	case <-aDone: // f never ran
		t.Fatal(aErr)
	}
	go func() {
		defer close(bDone)
		_ = b.s.WithBase(b.before, func(string) {
			close(bIn)
			<-aDone
			bSaw = os.Getenv("GIT_ALTERNATE_OBJECT_DIRECTORIES")
		})
	}()
	// Without one call after the other, b's f is in while a's runs.
	select {
	case <-bIn:
	case <-time.After(time.Second):
	}
	close(release)
	<-bDone

	if want := filepath.Join(b.s.Dir, "objects"); bSaw != want {
		t.Errorf("b's f saw GIT_ALTERNATE_OBJECT_DIRECTORIES %q after a's call ended, want %q", bSaw, want)
	}
}
