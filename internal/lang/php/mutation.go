package php

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// mutationReport is Mutation's report: Infection's JSON log and the root
// the run saw, as the log's paths are absolute.
type mutationReport struct {
	Root string
	Log  *struct{ Escaped, Uncovered []logEntry }
}

type logEntry struct {
	Mutator struct {
		MutatorName, OriginalFilePath, OriginalSourceCode, MutatedSourceCode string
		OriginalStartLine                                                    int
	}
}

// infection is the pinned Infection PHAR and its sha256 (#284). The PHAR
// bundles the Codeception adapter: the project's composer.lock stays as it
// is.
const (
	infectionURL = "https://github.com/infection/infection/releases/download/0.35.8/infection.phar"
	infectionSHA = "b2049ae1bff43d9dc82831c2833005005eb62d5180cd518892af93fc8e23ddc5"
)

// infectionFunc fetches the PHAR into the user's cache once and checks it,
// and defines infection: it writes Infection's config for the source dir
// $1 with the fields $3 and runs Infection for the suites $2 on one thread
// with coverage (coverageDriver) and the flags after $3. ponytail: the
// first run needs the network; an offline image can put the PHAR in the
// cache.
const infectionFunc = coverageDriver + `p=${XDG_CACHE_HOME:-$HOME/.cache}/todd/infection-0.35.8.phar
[ -f "$p" ] || { mkdir -p "${p%/*}" && curl -fsSL -o "$p.$$" ` + infectionURL + ` && echo "` + infectionSHA + `  $p.$$" | sha256sum -c - >/dev/null && mv "$p.$$" "$p"; } || exit 1
infection() {
rm -f .todd-infection.log || exit 1
printf '{"source": {"directories": ["%s"]}, "logs": {"json": ".todd-infection.log"}, "testFramework": "codeception", "tmpDir": ".todd-infection"%s}' "$1" "$3" > .todd-infection.json5
s=$2; shift 3
php "$p" --configuration=.todd-infection.json5 --threads=1 --no-interaction --no-progress --test-framework-options="$s" --initial-tests-php-options="$covopts" "$@" >&2
}
`

// infectionReport prints Infection's log on stdout, wrapped with the root
// the run saw (#1810). Without a log it fails.
const infectionReport = `
[ -f .todd-infection.log ] || { echo "Infection wrote no log" >&2; exit 1; }
printf '{"root": "%s", "log": ' "$(pwd -P)" && cat .todd-infection.log && echo '}'`

// testsCoverage runs the tests Codeception's suites and filter $1 match
// with coverage (covopts, from infectionFunc) into .todd-coverage, as
// Infection's --coverage reads it: junit.xml and coverage-xml/. A failing
// test does not stop the run.
const testsCoverage = `c=$(pwd -P)/.todd-coverage
php $covopts vendor/bin/codecept run --no-colors --xml "$c/junit.xml" -o 'coverage: {enabled: true, include: ["./*"], exclude: ["vendor/*", "tests/*"]}' --coverage-phpunit "$c/coverage-xml" "$1" >&2
shift
`

// Mutation runs Infection on the production files in dir (relative to the
// project root). It prints its report on stdout, so it names no file (Q149).
// ponytail: Infection cannot pick functions, so funcs is ignored and the
// whole dir is mutated; todd keeps the mutants on changed lines.
func (p PHP) Mutation(dir string, _ []string) ([]string, string) {
	return []string{"sh", "-c", infectionFunc + `infection "$@" || exit $?` + infectionReport, "sh", dir, p.Suites, "", "--with-uncovered"}, ""
}

// TestsMutation is Mutation with only the test methods named tests run
// against each mutant, each run stopped after limit (#477). Infection
// takes their coverage and skips its initial run of all tests: it runs
// only the mutants of the lines they ran and lists the others as uncovered,
// survivors as in Go: a test edit that stops running a line loses them.
// A line only a data provider ran is credited to the tests using it
// (providers.php's credit, #857), so its mutants run against them.
// Infection refuses coverage that ran no code of dir (exit 1, as any
// failure): then Mutation's run, after a run of all tests, stands in.
// ponytail: that run is Infection's own, with no credit: its mutants of
// provider-only lines are listed uncovered.
func (p PHP) TestsMutation(dir string, _, tests []string, limit time.Duration) ([]string, string) {
	return p.testsMutation(dir, tests, limit, `infection "$@" --coverage=.todd-coverage --skip-initial-tests --with-uncovered || infection "$1" "$2" "" --with-uncovered || exit $?`)
}

// testsMutation is TestsMutation whose Infection runs, on the tests'
// coverage and its stand-in, are the shell line run.
func (p PHP) testsMutation(dir string, tests []string, limit time.Duration, run string) ([]string, string) {
	named := p.NamedTestsCommand(limit, tests) // its last argument: suites and filter
	credit := `php $covopts -r '` + strings.ReplaceAll(strings.TrimPrefix(providersScript, "<?php\n"), "'", `'\''`) + `' -- credit "$2" "$c/coverage-xml" >&2 || exit $?` + "\n"
	return []string{"sh", "-c", infectionFunc + testsCoverage + credit + run + infectionReport, "sh", named[len(named)-1], dir, p.Suites,
		fmt.Sprintf(`, "timeout": %d`, int(limit.Seconds()))}, ""
}

// DiffMutation is Mutation of only the lines `git diff HEAD` adds or
// changes (#492, ADR 0010), in the base repo the cycle builds around it.
// If no test ran a line of the diff, Infection exits 0 and writes no log,
// listing not even the uncovered mutants: then, as when it fails,
// Mutation's run of the whole dir stands in, with no diff flag.
func (p PHP) DiffMutation(dir string) ([]string, string) {
	run := `infection "$@" && [ -f .todd-infection.log ] || infection "$1" "$2" "" --with-uncovered || exit $?`
	return append([]string{"sh", "-c", infectionFunc + run + infectionReport, "sh", dir, p.Suites, "", "--with-uncovered"}, gitDiffLines...), ""
}

// gitDiffLines are the flags of Infection's diff mode: the added and
// changed lines against HEAD, the base repo's commit.
var gitDiffLines = []string{"--git-diff-lines", "--git-diff-base=HEAD"}

// TestsDiffMutation is TestsMutation in diff mode (#492): if Infection
// fails on the tests' coverage or writes no log, as when they ran no line
// of the diff, the run of the whole dir with all tests stands in, with no
// diff flag.
func (p PHP) TestsDiffMutation(dir string, tests []string, limit time.Duration) ([]string, string) {
	argv, report := p.testsMutation(dir, tests, limit, `infection "$@" --coverage=.todd-coverage --skip-initial-tests --with-uncovered && [ -f .todd-infection.log ] || infection "$1" "$2" "" --with-uncovered || exit $?`)
	return append(argv, gitDiffLines...), report
}

// MutationRuns: Infection runs Codeception's suites, any test of any dir.
func (PHP) MutationRuns(string, string) bool { return true }

// ParseSurvivors reads the report: the escaped mutants and those no test
// ran. A report without a root or a log is an error (#1810).
func (PHP) ParseSurvivors(b []byte) ([]lang.Mutant, error) {
	var r mutationReport
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	if r.Root == "" || r.Log == nil {
		return nil, fmt.Errorf("want one object with root and log, got %q", b)
	}
	var out []lang.Mutant
	for _, e := range append(r.Log.Escaped, r.Log.Uncovered...) {
		m := e.Mutator
		file := strings.TrimPrefix(m.OriginalFilePath, r.Root+"/")
		d := diff(m.OriginalSourceCode, m.MutatedSourceCode)
		_, lines, _ := strings.Cut(d, "\n") // without the header: lines added above keep the ID
		out = append(out, lang.Mutant{
			File:    file,
			Line:    m.OriginalStartLine,
			Mutator: m.MutatorName,
			Diff:    d,
			ID:      fmt.Sprintf("%x", sha256.Sum256([]byte(file+"\x00"+m.MutatorName+"\x00"+lines))),
		})
	}
	return out, nil
}

// diff is a unified diff from a to b in one hunk without context: the
// lines between their common head and tail. Infection's own diff has no
// line numbers.
func diff(a, b string) string {
	as, bs := strings.SplitAfter(a, "\n"), strings.SplitAfter(b, "\n")
	head := 0
	for head < min(len(as), len(bs)) && as[head] == bs[head] {
		head++
	}
	tail := 0
	for tail < len(as)-head && tail < len(bs)-head && as[len(as)-1-tail] == bs[len(bs)-1-tail] {
		tail++
	}
	var d strings.Builder
	fmt.Fprintf(&d, "@@ -%d +%d @@\n", head+1, head+1)
	for _, l := range as[head : len(as)-tail] {
		d.WriteString("-" + l)
	}
	for _, l := range bs[head : len(bs)-tail] {
		d.WriteString("+" + l)
	}
	return d.String()
}
