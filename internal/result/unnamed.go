package result

import (
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// namedUnits are units without those of a package that no file of the tree
// in dir names (#2201, Q158): its tests cannot run, and its run would read as
// code that does not build. All of them if the language cannot tell a name.
// Only a unit that is a whole package asks for the listing: todd builds the
// name of a new package from its dir, and a package the map cannot answer for
// runs whole. nil (every test) stays nil, and none left is empty. A problem
// if the listing fails, times out or does not parse (Q104).
func namedUnits(l lang.Language, c runner.Config, dir string, units []lang.Unit) (named []lang.Unit, problem string) {
	if !slices.ContainsFunc(units, func(u lang.Unit) bool { return u.Test == "" }) {
		return units, ""
	}
	var files []string // also those .toddignore lists: their package has tests to run
	err := fs.WalkDir(os.DirFS(dir), ".", func(rel string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, rel)
		}
		return err
	})
	if err != nil {
		return nil, err.Error()
	}
	argv := l.DepsCommand()
	stdout, exit, timedOut, err := c.List(dir, argv)
	var of map[string]string
	if err == nil {
		of, err = l.PackagesOf(stdout, files)
	}
	if err != nil || exit != 0 || timedOut {
		return nil, fmt.Sprintf("the dependency listing %s failed (exit %d, timed out %v, %v), so the packages to run are unknown (Q104): fix what makes it fail, or go back to the last commit with git restore", strings.Join(argv, " "), exit, timedOut, err)
	}
	names := map[string]bool{}
	for _, name := range of {
		names[name] = true
	}
	if names[""] {
		return units, ""
	}
	return slices.DeleteFunc(slices.Clone(units), func(u lang.Unit) bool { return !names[u.Package] }), ""
}
