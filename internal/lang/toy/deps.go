package toy

import "strings"

// DepsCommand lists the files a build compiles, one record per line: a
// test file a test build compiles bare (#1410), a production one as
// "built<tab>file" (#1409), each of them in each package (#769) whose
// first line is no "#toy:build ignore".
func (Toy) DepsCommand() []string {
	return []string{"bash", "-c", `shopt -s globstar nullglob
for f in **/*.toy; do
	[ "$(head -n 1 "$f")" = "#toy:build ignore" ] && continue
	case $f in *_test.toy) echo "$f" ;; *) printf 'built\t%s\n' "$f" ;; esac
done
exit 0`}
}

// ParseDeps: the one package ".", which links only itself.
func (Toy) ParseDeps([]byte) (map[string][]string, error) {
	return map[string][]string{".": {"."}}, nil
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
