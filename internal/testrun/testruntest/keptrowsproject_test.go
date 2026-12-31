package testruntest

import (
	"testing"

	"github.com/s0enke/todd/internal/testrun"
)

// A row runs on the store of the project that it names, and says what the
// store answers otherwise (#2081).
func TestARowRunsOnTheStoreOfItsProject(t *testing.T) {
	r := KeptRow{
		Project: "p",
		Do:      saved(),
		See:     func(testrun.KeptMaps, string, string) []string { return []string{"a"} },
		Want:    []string{"a"},
	}
	var asked []string
	store := func(project string) testrun.KeptMaps {
		asked = append(asked, project)
		return &KeptMaps{}
	}
	if err := r.CheckNew(store, "/a", "/b"); err != nil || len(asked) != 1 || asked[0] != "p" {
		t.Errorf("error %v with the stores of %q, want none with the one of p", err, asked)
	}
	r.Want = []string{"b"}
	if r.CheckNew(store, "/a", "/b") == nil {
		t.Error("no error for another answer")
	}
}
