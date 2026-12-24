package golang

import (
	"path/filepath"
	"slices"
)

// TestFilePackagesCommand lists the packages of the files' dirs (#1921),
// also of a dir where no file is built, which ./... leaves out. -find: the
// packages' dependencies are not needed.
func (Go) TestFilePackagesCommand(files []string) []string {
	var dirs []string
	for _, f := range files {
		dirs = append(dirs, dirPattern(f))
	}
	return append([]string{"go", "list", "-e", "-find", "-json=ImportPath,Match,Module"}, slices.Compact(slices.Sorted(slices.Values(dirs)))...)
}

// ParseTestFilePackages reads its stream: a file's package is the one its
// dir's pattern matched. One without a module is a dir go list can't place,
// such as one outside the module: not known.
func (Go) ParseTestFilePackages(files []string, stdout []byte) (map[string]string, error) {
	all, err := listPackages(stdout)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, p := range all {
		for _, f := range files {
			if p.Module.Dir != "" && slices.Contains(p.Match, dirPattern(f)) {
				out[f] = p.ImportPath
			}
		}
	}
	return out, nil
}

// dirPattern is go list's pattern for file's dir, as its Match gives it back.
func dirPattern(file string) string {
	if dir := filepath.Dir(file); dir != "." {
		return "./" + dir
	}
	return "."
}
