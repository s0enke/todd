package toy

import (
	"strings"
	"time"
)

// run is toy's test runner, an sh script: for each _test.toy file, each
// test_ function (only those its arguments name, if any) runs in a
// subshell with the file sourced, and prints a "pass <test>" or
// "fail <test>" record.
const run = `for f in *_test.toy; do
	[ -e "$f" ] || continue
	for t in $(sed -n 's/^\(test_[A-Za-z0-9_]*\)() {$/\1/p' "$f"); do
		if [ $# -gt 0 ]; then case " $* " in *" $t "*) ;; *) continue ;; esac; fi
		if (. "./$f" && "$t"); then echo "pass $t"; else echo "fail $t"; fi
	done
done`

// NamedTestsCommand runs only the named tests, in any test file; none if
// it names none.
func (Toy) NamedTestsCommand(limit time.Duration, tests []string) []string {
	if len(tests) == 0 {
		return []string{"true"}
	}
	return append([]string{"sh", "-c", run, "sh"}, tests...)
}

// UnitResults reads the test command's records: each test is a unit of
// package ".", and whether it passed.
func (Toy) UnitResults(stdout []byte) map[[2]string]bool {
	out := map[[2]string]bool{}
	for line := range strings.Lines(string(stdout)) {
		if verdict, test, ok := strings.Cut(strings.TrimSuffix(line, "\n"), " "); ok {
			out[[2]string{".", test}] = verdict == "pass"
		}
	}
	return out
}
