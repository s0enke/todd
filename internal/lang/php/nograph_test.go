package php

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// PHP says that it has no package graph, so a reader can tell that from a
// list that failed (#2229).
func TestParseDepsSaysThatThereIsNoPackageGraph(t *testing.T) {
	if _, err := (PHP{}).ParseDeps(nil); !errors.Is(err, lang.ErrNoPackageGraph) {
		t.Errorf("got %v, want %v", err, lang.ErrNoPackageGraph)
	}
}
