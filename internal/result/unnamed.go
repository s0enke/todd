package result

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

func namedUnits(l lang.Language, c runner.Config, dir string, units []lang.Unit) (named []lang.Unit, problem string) {
	return runnableUnits(l, c, dir, nil, units)
}

// runnableUnits are units without those of a package that no file of the tree
// in dir names (#2201, Q158): its tests cannot run, and its run would read as
// code that does not build. All of them if the language cannot tell a name.
// nil (every test) if such a package has its name from pkgs, the packages of
// the map (package -> dir), and its dir still has files with a name: the
// package has another name now, as after an edit of the module line in go.mod.
// Only a unit that is a whole package asks for the listing: todd builds the
// name of a new package from its dir, and a package the map cannot answer for
// runs whole. nil stays nil, and none left is empty. A problem if the listing
// fails, times out or does not parse (Q104).
func runnableUnits(l lang.Language, c runner.Config, dir string, pkgs map[string]string, units []lang.Unit) (runnable []lang.Unit, problem string) {
	if !slices.ContainsFunc(units, func(u lang.Unit) bool { return u.Test == "" }) {
		return units, ""
	}
	var files []string
	err := fs.WalkDir(os.DirFS(dir), ".", func(rel string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, rel)
		}
		return err
	})
	if err != nil {
		return nil, fmt.Sprintf("todd cannot read its copy of the project (%v), so the packages to run are unknown (Q104): make the edit again", err)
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
	names, dirs := map[string]bool{}, map[string]bool{}
	for f, name := range of {
		names[name] = true
		dirs[path.Dir(f)] = true
	}
	if names[""] {
		return units, ""
	}
	runnable = []lang.Unit{} // none is not all
	for _, u := range units {
		if names[u.Package] {
			runnable = append(runnable, u)
			continue
		}
		for d := range dirs {
			if covcache.NamesDir(pkgs, u.Package, d) {
				return nil, ""
			}
		}
	}
	return runnable, ""
}
