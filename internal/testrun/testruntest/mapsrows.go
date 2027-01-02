package testruntest

import (
	"fmt"
	"maps"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/testrun"
)

// MapsRow is a row of the contract of testrun.Maps (#2389): what an adapter
// answers about the tree of a project with Disk, with Files set over it (path
// -> content).
type MapsRow struct {
	Name        string
	Disk, Files map[string]string
}

// Tree is the tree that the row asks about, by the hashes of its files.
func (r MapsRow) Tree() covermap.Tree {
	t := covermap.Tree{Files: map[string]string{}}
	for _, files := range []map[string]string{r.Disk, r.Files} {
		for file, content := range files {
			t.Files[file] = covermap.FileHash([]byte(content))
		}
	}
	return t
}

// Check runs the row on m, an adapter for the project root, which has Disk.
func (r MapsRow) Check(m testrun.Maps, root string) error {
	a := m.Map(testrun.MapQ{Root: root, Files: r.Files})
	if a.Problem != "" {
		return fmt.Errorf("the answer has the problem %q, want none", a.Problem)
	}
	if want := r.Tree().Files; !maps.Equal(a.Tree.Files, want) {
		return fmt.Errorf("the answer names the tree %v, want %v", a.Tree.Files, want)
	}
	return nil
}

// MapsRows is the contract of testrun.Maps: the port as todd wires it and the
// adapter in memory run every row. The caching adapter alone does not: the
// wiring scans the tree and names it in the answer.
var MapsRows = []MapsRow{
	{
		Name: "the answer names the tree that was read",
		Disk: map[string]string{
			"calc.toy":      "add() {\n\techo 1\n}\n",
			"calc_test.toy": ". ./calc.toy\ntest_all() {\n\t:\n}\n",
		},
		Files: map[string]string{"calc.toy": "add() {\n\techo 2\n}\n"},
	},
}
