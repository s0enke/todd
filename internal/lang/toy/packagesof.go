package toy

import (
	"path/filepath"
	"slices"
	"strings"
)

// PackagesOf reads DepsCommand's stdout: each of files, relative to the
// project root, that the project's tests can run -> its package, the dir. A
// file they cannot run is absent (#2201). A build-ignored file that a built
// file sources, also through other ignored files, is present: its package is
// that of the first built file, in sorted order, that sources it. A limit:
// the listing has a source line only if it is ". ./<path>.toy" with nothing
// before or after it, so an ignored file that is sourced only by another
// line, for example an indented one, is absent.
func (Toy) PackagesOf(stdout []byte, files []string) (map[string]string, error) {
	packages, sources := map[string]string{}, map[string][]string{}
	var built []string
	for line := range strings.Lines(string(stdout)) {
		switch fields := strings.Split(strings.TrimSuffix(line, "\n"), "\t"); len(fields) {
		case 3: // sources file path
			sources[fields[1]] = append(sources[fields[1]], filepath.Clean(fields[2]))
		default: // a test file, or built file
			f := fields[len(fields)-1]
			built = append(built, f)
			packages[f] = filepath.Dir(f)
		}
	}
	slices.Sort(built)
	for _, b := range built {
		todo := sources[b]
		for len(todo) > 0 {
			f := todo[0]
			todo = todo[1:]
			if _, ok := packages[f]; !ok {
				packages[f] = filepath.Dir(b)
				todo = append(todo, sources[f]...)
			}
		}
	}
	out := map[string]string{}
	for _, f := range files {
		if name, ok := packages[f]; ok {
			out[f] = name
		}
	}
	return out, nil
}
