package toy

import (
	"path/filepath"
	"strings"
)

// DepsCommand lists the files a build compiles, one record per line: a
// test file a test build compiles bare (#1410), a production one as
// "built<tab>file" (#1409), each of them in each package (#769) whose
// first line is no "#toy:build ignore"; a production one that holds the
// line "#toy:testing" also as "testing<tab>file" (#1684). Each line ". ./<path>.toy" of
// any .toy file, a build-ignored one too (a sourced file runs whatever
// its first line), is toy's import of path, relative to the root the
// tests run from: "sources<tab>file<tab>path".
func (Toy) DepsCommand() []string {
	return []string{"bash", "-c", `shopt -s globstar nullglob
for f in **/*.toy; do
	if [ "$(head -n 1 "$f")" != "#toy:build ignore" ]; then
		case $f in *_test.toy) echo "$f" ;; *) printf 'built\t%s\n' "$f"; grep -qx '#toy:testing' "$f" && printf 'testing\t%s\n' "$f" ;; esac
	fi
	sed -n 's|^\. \./\(.*\.toy\)$|\1|p' "$f" | while IFS= read -r s || [ -n "$s" ]; do printf 'sources\t%s\t%s\n' "$f" "$s"; done
done
exit 0`}
}

// ParseDeps: the one package ".", which links only itself.
func (Toy) ParseDeps([]byte) (map[string][]string, error) {
	return map[string][]string{".": {"."}}, nil
}

// TestDepDirs are the dirs the tests of the package in dir link (#1409):
// those of its built files and of each file they source, through what
// that sources in turn; none for a dir without a built file.
func (Toy) TestDepDirs(stdout []byte, dir string) (map[string]bool, error) {
	var todo []string
	sources := map[string][]string{}
	for line := range strings.Lines(string(stdout)) {
		switch fields := strings.Split(strings.TrimSuffix(line, "\n"), "\t"); fields[0] {
		case "content": // of TestCallsCommand
		case "sources":
			sources[fields[1]] = append(sources[fields[1]], fields[2])
		default: // a test file, or built file
			if f := fields[len(fields)-1]; filepath.Dir(f) == dir {
				todo = append(todo, f)
			}
		}
	}
	out, seen := map[string]bool{}, map[string]bool{}
	for len(todo) > 0 {
		f := todo[0]
		todo = todo[1:]
		if !seen[f] {
			seen[f] = true
			out[filepath.Dir(f)] = true
			todo = append(todo, sources[f]...)
		}
	}
	return out, nil
}

// BuiltTestFiles are the test files DepsCommand lists bare, one per line; a
// line with a tab is another record (#1409).
func (Toy) BuiltTestFiles(stdout []byte) (map[string]bool, error) {
	out := map[string]bool{}
	for line := range strings.Lines(string(stdout)) {
		if !strings.Contains(line, "\t") {
			out[strings.TrimSuffix(line, "\n")] = true
		}
	}
	return out, nil
}

// BuiltFiles are the production files DepsCommand lists as built (#1409).
func (Toy) BuiltFiles(stdout []byte) (map[string]bool, error) {
	out := map[string]bool{}
	for line := range strings.Lines(string(stdout)) {
		if f, ok := strings.CutPrefix(strings.TrimSuffix(line, "\n"), "built\t"); ok {
			out[f] = true
		}
	}
	return out, nil
}
