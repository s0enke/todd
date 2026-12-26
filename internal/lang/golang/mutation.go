package golang

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// mutago is the pinned mutation tool (#124). It needs Go >= 1.26.6
// (GOTOOLCHAIN=auto fetches it) and CGO_ENABLED=0 to build on linux/arm64.
const mutago = "github.com/quality-gates/mutago/v2/cmd/mutago@v2.10.37"

// mutagoRun writes mutago's config, then runs mutago with the arguments that
// follow. The config writes report.json, mutates files without tests and
// with build tags too (mutago skips both by default) and enables only the
// mutators of the go-mutesting todd used before (mutago's others: #125).
// A line that only reads GOMAXPROCS is not mutated: any n < 1 only reads
// it, so 0 -> -1 is a mutant no test can detect (#109; debt: a line
// pattern, not the resolved call, Q73).
//
// Led by --todd-limit=<s> --todd-run=<regex>, mutago runs each mutant
// through todd's wrapper, .todd-exec.sh (#754): mutago's own run folds a
// timeout into killed (#410). The wrapper builds the mutant with an
// overlay, runs the tests in the package dir (the last argument) up to the
// limit, once per -test.run pattern (separated by spaces, which no test name
// holds, #1292), stopping at the first failing test (Q80,
// #995: only whether a test detects the mutant counts), and tells mutago
// by exit code alone: 0 a test failed (killed), 1 none did (escaped), 2 it
// does not build (skipped), 4 timed out (errored: todd reruns it alone).
// mutago's own limit is off: a build is not the tests' time;
// TODD_MUTATION_TIMEOUT bounds the run. A limit of 0 or a rerun's alone
// times the unmutated tests first, as mutago did, and gives each mutant
// twice that plus 10 s (a copy of Q84's rule for the no-preamble path,
// #754, whole seconds). Tests that do not build or fail unmutated stop the
// run, naming the package. Then, under every limit, the wrapper runs once
// on a production file of the package, unmutated: anything but 1
// (escaped) stops the run, as a wrapper that fails there would make every
// mutant unconfirmed. A third leading argument runs that preamble once per
// package (#974): --todd-prepare prints the tests' time and its own time
// on stdout (#1809) and stops before mutago, and Go turns the tests'
// time into the limit by Q84's rule (#754); --todd-checked skips the
// self-check: the preamble ran it, or a rerun alone after a helper run trusts
// the test run port's answer, whose tests ran with the same exit rule (#1790).
const mutagoRun = `printf 'json_output: true\nskip_without_test: false\nskip_with_build_tags: false\nenable_mutators: [arithmetic/assignment, arithmetic/base, arithmetic/bitwise, branch/case, branch/else, branch/if, conditional/negated, expression/comparison, expression/logical, expression/remove, loop/break, loop/condition, numbers/decrementer, numbers/incrementer, statement/remove]\nignore_source_lines:\n  - ^\\s*\\w+ := runtime\\.GOMAXPROCS\\(0\\)$\n' > .todd-mutago.yaml || exit 3
export GOFLAGS="-trimpath $GOFLAGS" CGO_ENABLED=0
case $1 in --todd-limit=*)
	limit=${1#--todd-limit=} run=${2#--todd-run=} mode=
	shift 2
	case $1 in --todd-prepare|--todd-checked) mode=$1; shift ;; esac
	for dir; do :; done
	s0=$(date +%s%N)
	testns=0
	cat > .todd-exec.sh <<'EOF' || exit 3
t=$(mktemp -d) || exit 3
trap 'rm -rf "$t"' EXIT
printf '{"Replace":{"%s":"%s"}}' "$(realpath "$MUTATE_ORIGINAL")" "$(realpath "$MUTATE_CHANGED")" > "$t/o.json" || exit 3
go test -c -overlay="$t/o.json" -o "$t/b" "$2" >&2 || exit 2
[ -e "$t/b" ] || exit 1
cd "$2" || exit 3
l=$1; shift 2
[ $# = 0 ] && set -- ''
for p; do
	timeout -k 5 "$l" "$t/b" -test.run="$p" -test.failfast -test.paniconexit0 >&2
	s=$?; if [ "$s" = 124 ] || [ "$s" -ge 128 ]; then exit 4; elif [ "$s" != 0 ]; then exit 0; fi
done
exit 1
EOF
	if [ "$limit" = 0 ] || [ "$limit" = alone ]; then
		t=$(mktemp -d) || exit 3
		go test -c -o "$t/b" "$dir" >&2 || { echo "todd: the tests of $dir do not build unmutated" >&2; exit 3; }
		s=$(date +%s%N)
		if [ -e "$t/b" ]; then
			(
				cd "$dir" || exit 1
				set -f
				set -- $run
				[ $# = 0 ] && set -- ''
				for p; do "$t/b" -test.run="$p" -test.paniconexit0 >&2 || exit 1; done
			) || { echo "todd: the tests of $dir fail unmutated" >&2; exit 3; }
		fi
		testns=$(( $(date +%s%N) - s ))
		# no-preamble path only: a copy of Q84's rule, 2x + 10 s (#754);
		# the preamble path recomputes the limit in Go from test_ns.
		limit=$(( testns * 2 / 1000000000 + 10 ))
		rm -rf "$t"
	fi
	if [ "$mode" != --todd-checked ]; then
		for f in "$dir"/*.go; do
			case $f in *_test.go) continue ;; esac
			[ -e "$f" ] || break
			set -f # $run's patterns split at spaces, but are not globbed
			MUTATE_ORIGINAL=$f MUTATE_CHANGED=$f sh .todd-exec.sh "$limit" "$dir" $run >&2
			[ $? = 1 ] || { echo "todd: the mutation wrapper fails on the unmutated tests of $dir" >&2; exit 3; }
			break
		done
	fi
	if [ "$mode" = --todd-prepare ]; then
		printf '{"test_ns": %s, "ns": %s}\n' "$testns" "$(( $(date +%s%N) - s0 ))"
		exit 0
	fi
	set -- "--exec=sh .todd-exec.sh $limit $dir${run:+ $run}" --exec-timeout=0 "$@" ;;
esac
exec go run ` + mutago + ` --config=.todd-mutago.yaml "$@"`

// Mutation runs mutago on the production files of the package in dir
// (relative to the project root), only the functions funcs unless nil. The
// target stays the package dir (#99). It writes report.json into the root.
// Each mutant runs all tests of the package in todd's wrapper, so its limit
// is 1.5x their unmutated run, timed first (Q56's factor): a timeout
// measured on the affected tests was too short for the package's (#309).
// The whole run stays under TODD_MUTATION_TIMEOUT.
func (Go) Mutation(dir string, funcs []string) (argv []string, reportFile string) {
	return mutagoArgv(dir, funcs, "--todd-limit=0", "--todd-run="), "report.json"
}

// DiffMutation is Mutation of only the lines `git diff HEAD` in the root
// changes; the root needs a git repo whose HEAD is the base (#361).
func (Go) DiffMutation(dir string) (argv []string, reportFile string) {
	return []string{"sh", "-c", mutagoRun, "sh", "--todd-limit=0", "--todd-run=", "--git-diff-lines", "--git-diff-base=HEAD", "./" + filepath.ToSlash(dir)}, "report.json"
}

// TestsMutation is Mutation with only tests run against each mutant (`go
// test -run`), each run stopped after limit: todd's, as timing only those
// tests would give a shorter one (#497).
func (Go) TestsMutation(dir string, funcs, tests []string, limit time.Duration) (argv []string, reportFile string) {
	return mutagoArgv(dir, funcs, testsFlags(tests, limit)...), "report.json"
}

// TestsDiffMutation is DiffMutation with only tests run against each
// mutant, each run stopped after limit, as in TestsMutation (#496).
func (Go) TestsDiffMutation(dir string, tests []string, limit time.Duration) (argv []string, reportFile string) {
	argv = append([]string{"sh", "-c", mutagoRun, "sh"}, testsFlags(tests, limit)...)
	return append(argv, "--git-diff-lines", "--git-diff-base=HEAD", "./"+filepath.ToSlash(dir)), "report.json"
}

// DiffMutationOf is DiffMutation of the changed lines in funcs only (#754).
func (g Go) DiffMutationOf(dir string, funcs []string) ([]string, string) {
	argv, report := g.DiffMutation(dir)
	return matching(argv, funcs), report
}

// TestsDiffMutationOf is TestsDiffMutation of the changed lines in funcs
// only (#754).
func (g Go) TestsDiffMutationOf(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	argv, report := g.TestsDiffMutation(dir, tests, limit)
	return matching(argv, funcs), report
}

// matching is argv, a mutagoRun call, mutating only funcs unless nil:
// --match before the package dir, its last argument.
func matching(argv, funcs []string) []string {
	if funcs == nil {
		return argv
	}
	out := append([]string{}, argv[:len(argv)-1]...)
	return append(out, "--match=^("+strings.Join(funcs, "|")+")$", argv[len(argv)-1])
}

// testsFlags are mutagoRun's flags to run only tests against each mutant,
// each run stopped after limit: the top-level tests in one -run pattern and
// each data set in its own, every level whole (#1292, roborev 767), so a
// data set runs without its parent's other data sets, failing ones too
// (roborev 713). The data sets' patterns are sorted and each once (roborev
// 770): the wrapper stops at the first failing one. None select no test.
func testsFlags(tests []string, limit time.Duration) []string {
	var top [][]string
	var patterns []string
	for _, t := range tests {
		if l := strings.Split(t, "/"); len(l) > 1 {
			patterns = append(patterns, levelPattern([][]string{l}))
		} else {
			top = append(top, l)
		}
	}
	slices.Sort(patterns)
	patterns = slices.Compact(patterns)
	if len(top) > 0 {
		patterns = append([]string{levelPattern(top)}, patterns...)
	}
	run := "^()$"
	if len(patterns) > 0 {
		run = strings.Join(patterns, " ")
	}
	return []string{fmt.Sprintf("--todd-limit=%d", int(limit.Seconds())), "--todd-run=" + run}
}

// MutantList lists the mutants Mutation would run, without running tests:
// `true` is each mutant's test, so every mutant lands under killed
// (research/one-pass-poc.md). ParseMutation reads the list.
func (Go) MutantList(dir string, funcs []string) (argv []string, reportFile string) {
	return mutagoArgv(dir, funcs, "--exec=true"), "report.json"
}

// DiffMutantList is MutantList of only the lines `git diff HEAD` changes
// (#361), listed in the base repo runner.BaseRepo builds, so mutago filters
// to the diff and the pass-one helper runs exactly that set (#1102).
func (Go) DiffMutantList(dir string) (argv []string, reportFile string) {
	return []string{"sh", "-c", mutagoRun, "sh", "--exec=true", "--git-diff-lines", "--git-diff-base=HEAD", "./" + filepath.ToSlash(dir)}, "report.json"
}

// DiffMutantListOf is DiffMutantList of the changed lines in funcs only
// (#754, #1102): --match narrows the listing as it narrows the run, so a
// funcs-narrowed diff run and its pass-one listing stay the same set.
func (g Go) DiffMutantListOf(dir string, funcs []string) ([]string, string) {
	argv, report := g.DiffMutantList(dir)
	return matching(argv, funcs), report
}

// Parts splits a whole package's run by the checksums of its listing
// (#980): each part's run blacklists the others' (.todd-skip).
func (Go) Parts(listing []byte, n int) ([]map[string]string, error) {
	return partsOf(listing, n)
}

// Part is a whole package's run argv that reads .todd-skip (#980).
func (Go) Part(argv []string) []string {
	return skipping(argv)
}

// mutagoArgv runs mutago with flags on the package in dir, only the
// functions funcs unless nil.
func mutagoArgv(dir string, funcs []string, flags ...string) []string {
	argv := append([]string{"sh", "-c", mutagoRun, "sh"}, flags...)
	if funcs != nil {
		argv = append(argv, "--match=^("+strings.Join(funcs, "|")+")$")
	}
	return append(argv, "./"+filepath.ToSlash(dir))
}

// report is the part of report.json todd reads.
type report struct{ Killed, Escaped, NotCovered, Errored []entry }

// read reads report.json. A mutant the tool errored on after todd's
// wrapper ran (mutago gives it its diff first) was neither killed nor
// survived: its run told nothing, so it is unconfirmed (#754). One errored
// without a diff failed in the tool before any test ran (mutago under
// -cover, #809): an error names each, so a gate fails closed (Q101).
// Skipped mutants, those that do not compile, are not read.
func read(data []byte) (report, error) {
	var r report
	if err := json.Unmarshal(data, &r); err != nil {
		return r, err
	}
	var names []string
	for _, m := range mutants(r.Errored) {
		if m.Diff == "" {
			names = append(names, fmt.Sprintf("%s:%d %s", m.File, m.Line, m.Mutator))
		}
	}
	if len(names) > 0 {
		return r, errors.New("the mutation tool errored on " + strings.Join(names, ", "))
	}
	return r, nil
}

type entry struct {
	Mutator struct {
		MutatorName       string
		OriginalFilePath  string
		OriginalStartLine int
	}
	Diff string
	ID   string // stable across line shifts: hashes the changed line text
}

func mutants(entries ...[]entry) []lang.Mutant {
	var out []lang.Mutant
	for _, es := range entries {
		for _, e := range es {
			out = append(out, lang.Mutant{
				File:    e.Mutator.OriginalFilePath,
				Line:    e.Mutator.OriginalStartLine,
				Mutator: e.Mutator.MutatorName,
				Diff:    e.Diff,
				ID:      e.ID,
			})
		}
	}
	return out
}

// ParseMutation reads report.json: detected are the killed mutants (mutago
// counts a timed out mutant as killed).
func (Go) ParseMutation(data []byte) ([]lang.Mutant, error) {
	r, err := read(data)
	if err != nil {
		return nil, err
	}
	return mutants(r.Killed), nil
}

// ParseUnconfirmed reads report.json: the mutants whose run told nothing
// (#754).
func (Go) ParseUnconfirmed(data []byte) ([]lang.Mutant, error) {
	r, err := read(data)
	if err != nil {
		return nil, err
	}
	return mutants(r.Errored), nil
}

// Rerun is the mutation run argv of only the mutant id, by mutago's stable
// id, before the package dir, argv's last argument (#754). A timed limit
// becomes a rerun's (mutagoRun); todd's own is pass two's already (Q82).
func (Go) Rerun(argv []string, id string) []string {
	out := append([]string{}, argv[:len(argv)-1]...)
	for i, a := range out {
		if a == "--todd-limit=0" {
			out[i] = "--todd-limit=alone"
		}
	}
	return append(out, "--run-mutant-id="+id, argv[len(argv)-1])
}

// Planned is the run's argv planned in one place (#400): a rerun of one
// mutant (Rerun) and, with the tests checked by the preamble or the test run
// port's answer (#1790), the limit core gives it (#1136)
// for both a timed 0 and a rerun's alone, with the self-check skipped;
// todd's own limit stays. mutation composes neither.
func (g Go) Planned(argv []string, run lang.MutationRun) []string {
	if run.Mutant != "" {
		argv = g.Rerun(argv, run.Mutant)
	}
	if run.Limit != 0 {
		out := withMode(argv, "--todd-checked")
		for i, a := range out {
			switch a {
			case "--todd-limit=0", "--todd-limit=alone":
				out[i] = fmt.Sprintf("--todd-limit=%d", int(run.Limit.Seconds()))
			}
		}
		return out
	}
	return argv
}

// Preamble is the mutation run argv with --todd-prepare (#974): mutagoRun
// times and self-checks, prints the times on stdout (#1809) and stops.
func (Go) Preamble(argv []string) ([]string, string) {
	return withMode(argv, "--todd-prepare"), ""
}

// Times reads the preamble's stdout (#1136, #1809): timed is the unmutated
// tests' timed run, own the preamble's own time. Anything but one object
// with both is an error.
func (Go) Times(data []byte) (timed, own time.Duration, err error) {
	var p struct {
		TestNs *int64 `json:"test_ns"`
		Ns     *int64
	}
	d := json.NewDecoder(strings.NewReader(string(data)))
	d.DisallowUnknownFields()
	if err := d.Decode(&p); err != nil || !json.Valid(data) || p.TestNs == nil || p.Ns == nil {
		return 0, 0, fmt.Errorf("want one object with test_ns and ns, got %q", data)
	}
	return time.Duration(*p.TestNs), time.Duration(*p.Ns), nil
}

// withMode is argv with mode after its --todd-run= argument, mutagoRun's
// third leading argument.
func withMode(argv []string, mode string) []string {
	var out []string
	for _, a := range argv {
		out = append(out, a)
		if strings.HasPrefix(a, "--todd-run=") {
			out = append(out, mode)
		}
	}
	return out
}

// Resolve is report.json with each errored mutant judged by its rerun's
// report (#754): killed, or errored again after the wrapper ran (a diff: a
// second timeout, Q77), moves it to killed; escaped moves it to escaped; a
// rerun without it, or errored before the wrapper ran (no diff), is an
// error. A deferring helper's timed-out mutants are judged the same way
// (#1427).
// The rest of the report stays; its stats are not recounted (todd reads
// only the lists).
func (Go) Resolve(data []byte, reruns map[string][]byte) ([]byte, error) {
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	var lists struct{ Killed, Escaped, Errored, TimedOut []json.RawMessage }
	_ = json.Unmarshal(data, &lists) // it read as doc
	lists.Errored = append(lists.Errored, lists.TimedOut...) // a deferring helper's wall timeouts, rerun alone the same way (#1427)
	delete(doc, "timedOut")
	has := func(es []entry, id string) bool {
		for _, e := range es {
			if e.ID == id {
				return true
			}
		}
		return false
	}
	for _, raw := range lists.Errored {
		var e entry
		_ = json.Unmarshal(raw, &e) // it read with the report
		var rerun report
		_ = json.Unmarshal(reruns[e.ID], &rerun) // unreadable: no verdict
		// errored after the wrapper ran: mutago gave them a diff
		var ran []entry
		for _, x := range rerun.Errored {
			if x.Diff != "" {
				ran = append(ran, x)
			}
		}
		switch {
		case has(rerun.Escaped, e.ID):
			lists.Escaped = append(lists.Escaped, raw)
		case has(rerun.Killed, e.ID) || has(ran, e.ID):
			lists.Killed = append(lists.Killed, raw)
		default:
			return nil, fmt.Errorf("the rerun of %s:%d %s has no verdict", e.Mutator.OriginalFilePath, e.Mutator.OriginalStartLine, e.Mutator.MutatorName)
		}
	}
	doc["killed"], _ = json.Marshal(lists.Killed)
	doc["escaped"], _ = json.Marshal(lists.Escaped)
	delete(doc, "errored")
	return json.Marshal(doc)
}

// ParseSurvivors reads report.json: the escaped mutants and those on code
// no test ran.
func (Go) ParseSurvivors(data []byte) ([]lang.Mutant, error) {
	r, err := read(data)
	if err != nil {
		return nil, err
	}
	return mutants(r.Escaped, r.NotCovered), nil
}
