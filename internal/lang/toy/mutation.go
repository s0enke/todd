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
// the line it removed, as it was. If the first test that did not pass
// failed, a "caught <file> <line> <test>" record names it (#2133); after a
// panic there is none. If the run ended by its tests and told all that it read,
// a "reads <file> <line>" record says so (#2197), followed by a
// "read <file> <line> <name>" record per file and a
// "listed <file> <line> <name>" record per folder. A mutant bash -n rejects (a removed fi,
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
		o=$(toy_dir=$d bash -c "$r" bash $tests)
		t=$(grep -m 1 -E '^(fail|panic) ' <<< "$o")
		if [ -n "$t" ]; then k=killed; else k=survived; fi
		printf '%s %s %s %s\n' "$k" "$f" "$l" "$(sed -n "${l}p" "$f.orig")" >> "$out"
		case "$t" in "fail "*) echo "caught $f $l ${t#fail }" >> "$out" ;; esac
		awk -v m="$f $l" '
			/^(panic|build-failed|untold) / { unknown = 1 }
			/^(read|listed) / && !seen[$0]++ { recs = recs $1 " " m " " $2 "\n" }
			END { if (!unknown) printf "reads %s\n%s", m, recs }' <<< "$o" >> "$out"
	done
	mv "$f.orig" "$f"
done`

// Mutation runs toy's mutation runner on the production files of the
// package in dir: only the functions funcs unless nil.
func (Toy) Mutation(dir string, funcs []string) ([]string, string) {
	return append([]string{"bash", "-c", mutate, "bash", trace + "\n" + run, "", report, dir}, funcs...), report
}

// TestsMutation is Mutation with only tests run against each mutant. The
// limit is not passed on: todd's own run timeout stops the run.
func (Toy) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	return append([]string{"bash", "-c", mutate, "bash", trace + "\n" + run, strings.Join(tests, " "), report, dir}, funcs...), report
}

// MutantList lists the mutants Mutation would run: its runner panics on
// every mutant without running a test, so each lands as killed, by no test.
func (Toy) MutantList(dir string, funcs []string) ([]string, string) {
	return append([]string{"bash", "-c", mutate, "bash", "echo 'panic list'", "", report, dir}, funcs...), report
}

// CaughtBy reads the mutation report's caught records: the test that caught
// each mutant, by the mutant's ID.
func (Toy) CaughtBy(report []byte) map[string]string {
	by := map[string]string{}
	for line := range strings.Lines(string(report)) {
		if f := strings.Fields(line); f[0] == "caught" {
			by[f[1]+":"+f[2]] = f[3]
		}
	}
	return by
}

// MutantReads reads the mutation report's reads records (#2197): what the run
// of each mutant read, by the mutant's ID, from the read and listed records
// after its reads record. Without a reads record it is not known.
func (Toy) MutantReads(report []byte) map[string]*lang.Reads {
	reads := map[string]*lang.Reads{}
	for line := range strings.Lines(string(report)) {
		f := strings.Fields(line)
		switch f[0] {
		case "reads":
			reads[f[1]+":"+f[2]] = &lang.Reads{}
		case "read":
			r := reads[f[1]+":"+f[2]]
			r.Files = append(r.Files, f[3])
		case "listed":
			r := reads[f[1]+":"+f[2]]
			r.Dirs = append(r.Dirs, f[3])
		}
	}
	return reads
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
