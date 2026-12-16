package toy

import "strings"

// DepsCommand lists the test files a test build compiles (#1410), one per
// line: each package's (#769) _test.toy files whose first line is no
// "#toy:build ignore".
func (Toy) DepsCommand() []string {
	return []string{"bash", "-c", `shopt -s globstar nullglob
for f in **/*_test.toy; do [ "$(head -n 1 "$f")" = "#toy:build ignore" ] || echo "$f"; done
exit 0`}
}

// ParseDeps: the one package ".", which links only itself.
func (Toy) ParseDeps([]byte) (map[string][]string, error) {
	return map[string][]string{".": {"."}}, nil
}

// BuiltTestFiles are the files DepsCommand lists.
func (Toy) BuiltTestFiles(stdout []byte) (map[string]bool, error) {
	out := map[string]bool{}
	for line := range strings.Lines(string(stdout)) {
		out[strings.TrimSuffix(line, "\n")] = true
	}
	return out, nil
}
