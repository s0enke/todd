package toy

import (
	"strconv"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// report is where the mutation run writes its records.
const report = ".todd-toy-mutation"

// mutate is toy's mutation runner, a bash script. Its arguments: the test
// runner, the tests it runs (space-separated; all if none), the report,
// the package's dir, then the functions to mutate (all if none). Toy's one
// mutator removes a statement: each body line of the dir's production
// files in turn becomes ":", the package's tests run (toy_dir, #769), and
// a "killed <file> <line> <text>" record goes to the report when a test
// fails or panics (#815), else "survived <file> <line> <text>"; text is
// the line it removed, as it was. A mutant bash -n rejects (a removed fi,
// a case pattern) is no mutant and leaves no record, as Go's tools drop
// one that does not compile (Q101, #840); nor is a ;; line, which is no
// statement (#877), nor a comment line (#1648).
const mutate = `r=$1 tests=$2 out=$3 d=$4
shift 4
p=${d#.}; p=${p:+$p/}
want=" $* "
: > "$out"
for f in "$p"*.toy; do
	case "$f" in *_test.toy) continue ;; esac
	cp "$f" "$f.orig"
	for l in $(awk -v want="$want" '
		/^[A-Za-z0-9_]+\(\) \{$/ { name = substr($0, 1, index($0, "(") - 1); body = 1; next }
		body && $0 == "}" { body = 0; next }
		body && $0 !~ /^[ \t]*;;[ \t]*$/ && $0 !~ /^[ \t]*#/ && (want == "  " || index(want, " " name " ")) { print NR }' "$f.orig"); do
		awk -v l="$l" 'NR == l { print ":"; next } { print }' "$f.orig" > "$f"
		bash -n "$f" 2>/dev/null || continue
		if toy_dir=$d bash -c "$r" bash $tests | grep -qE '^(fail|panic) '; then k=killed; else k=survived; fi
		printf '%s %s %s %s\n' "$k" "$f" "$l" "$(sed -n "${l}p" "$f.orig")" >> "$out"
	done
	mv "$f.orig" "$f"
done`

// Mutation runs toy's mutation runner on the production files of the
// package in dir: only the functions funcs unless nil.
func (Toy) Mutation(dir string, funcs []string) ([]string, string) {
	return append([]string{"bash", "-c", mutate, "bash", run, "", report, dir}, funcs...), report
}

// TestsMutation is Mutation with only tests run against each mutant. The
// limit is not passed on: todd's own run timeout stops the run.
func (Toy) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	return append([]string{"bash", "-c", mutate, "bash", run, strings.Join(tests, " "), report, dir}, funcs...), report
}

// MutantList lists the mutants Mutation would run: its runner fails every
// mutant without running a test, so each lands as killed.
func (Toy) MutantList(dir string, funcs []string) ([]string, string) {
	return append([]string{"bash", "-c", mutate, "bash", "echo 'fail list'", "", report, dir}, funcs...), report
}

// ParseMutation reads the mutation report: the mutants a test killed.
func (Toy) ParseMutation(report []byte) ([]lang.Mutant, error) {
	return mutants(report, "killed"), nil
}

// ParseSurvivors reads the mutation report: the mutants no test killed.
func (Toy) ParseSurvivors(report []byte) ([]lang.Mutant, error) {
	return mutants(report, "survived"), nil
}

// mutants are the report's records of kind. Each one's diff replaces its
// line with ":", as the run did.
func mutants(report []byte, kind string) []lang.Mutant {
	var out []lang.Mutant
	for line := range strings.Lines(string(report)) {
		f := strings.SplitN(strings.TrimSuffix(line, "\n"), " ", 4)
		if f[0] != kind {
			continue
		}
		n, _ := strconv.Atoi(f[2])
		out = append(out, lang.Mutant{
			File: f[1], Line: n, Mutator: "statement/remove", ID: f[1] + ":" + f[2],
			Diff: "@@ -" + f[2] + " +" + f[2] + " @@\n-" + f[3] + "\n+:\n",
		})
	}
	return out
}
