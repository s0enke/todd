package toy

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// ParseTestPackages reads DepsCommand's stream: the dirs of toy's testing
// helpers (#629, #1684), as Go's rule has them. A dir with a "testing"
// record (a non-test file that holds the line "#toy:testing") is test code,
// unless a production file sources one of its files, also through other
// files. Every other dir with a built file is production.
func (Toy) ParseTestPackages(stdout []byte) ([]string, error) {
	var built []string
	inDir := map[string][]string{} // a dir is a package: its files go production together
	marked := map[string]bool{}
	sources := map[string][]string{}
	for line := range strings.Lines(string(stdout)) {
		switch fields := strings.Split(strings.TrimSuffix(line, "\n"), "\t"); fields[0] {
		case "sources":
			file, path := fields[1], fields[2]
			sources[file] = append(sources[file], path)
		case "built":
			built = append(built, fields[1])
		case "testing":
			marked[filepath.Dir(fields[1])] = true
		}
	}
	production := map[string]bool{}
	var todo []string
	for _, f := range built {
		inDir[filepath.Dir(f)] = append(inDir[filepath.Dir(f)], f)
		if !marked[filepath.Dir(f)] {
			todo = append(todo, f)
		}
	}
	for len(todo) > 0 {
		f := todo[0]
		todo = todo[1:]
		if !production[f] {
			production[f] = true
			todo = append(append(todo, sources[f]...), inDir[filepath.Dir(f)]...)
		}
	}
	for f := range production {
		delete(marked, filepath.Dir(f))
	}
	return slices.Sorted(maps.Keys(marked)), nil
}

// WithTestPackages is k with the .toy files in these dirs, relative to the
// root, as test code (#629, #1684).
func (k Toy) WithTestPackages(dirs []string) lang.Language {
	k.testPackages = strings.Join(dirs, "\n")
	return k
}

// TestFilePackagesCommand is none: a toy file's package is its dir (#1917).
func (Toy) TestFilePackagesCommand([]string) []string { return nil }

// ParseTestFilePackages names each file's dir, also of a file no build
// compiles: toy knows every file's package (#1917).
func (Toy) ParseTestFilePackages(files []string, _ []byte) (map[string]string, error) {
	out := map[string]string{}
	for _, f := range files {
		out[f] = filepath.Dir(f)
	}
	return out, nil
}

// TestPackages are the dirs WithTestPackages set (#1684); nil for none.
func (k Toy) TestPackages() []string {
	if k.testPackages == "" {
		return nil
	}
	return strings.Split(k.testPackages, "\n")
}
