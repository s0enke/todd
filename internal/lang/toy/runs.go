package toy

import (
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// run is toy's test runner, an sh script. A .toy file sh -n rejects is
// toy's build failure: it prints a "build-failed <file>" record and runs
// no test. Else for each _test.toy file, each test_ function (only those
// its arguments name, if any) runs in a subshell with the file sourced,
// and prints a "pass <test>" or "fail <test>" record.
const run = `for f in *.toy; do sh -n "$f" 2>/dev/null || { echo "build-failed $f"; exit 0; }; done
for f in *_test.toy; do
	[ -e "$f" ] || continue
	for t in $(sed -n 's/^\(test_[A-Za-z0-9_]*\)() {$/\1/p' "$f"); do
		if [ $# -gt 0 ]; then case " $* " in *" $t "*) ;; *) continue ;; esac; fi
		if (. "./$f" && "$t"); then echo "pass $t"; else echo "fail $t"; fi
	done
done`

// NamedTestsCommand runs only the named tests, in any test file; none if
// it names none.
func (Toy) NamedTestsCommand(limit time.Duration, tests []string) []string {
	return named(tests)
}

// UnitsCommand runs the tests of units; none if none. The limit is not
// passed on: todd's own run timeout stops it.
func (Toy) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	var tests []string
	for _, u := range units {
		tests = append(tests, u.Test)
	}
	return named(tests)
}

// named runs the named tests; none if none.
func named(tests []string) []string {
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
