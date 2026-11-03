package golang

import (
	"encoding/json"
	"path/filepath"
	"strings"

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
const mutagoRun = `printf 'json_output: true\nskip_without_test: false\nskip_with_build_tags: false\nenable_mutators: [arithmetic/assignment, arithmetic/base, arithmetic/bitwise, branch/case, branch/else, branch/if, conditional/negated, expression/comparison, expression/logical, expression/remove, loop/break, loop/condition, numbers/decrementer, numbers/incrementer, statement/remove]\nignore_source_lines:\n  - ^\\s*\\w+ := runtime\\.GOMAXPROCS\\(0\\)$\n' > .todd-mutago.yaml && GOFLAGS="-trimpath $GOFLAGS" CGO_ENABLED=0 exec go run ` + mutago + ` --config=.todd-mutago.yaml "$@"`

// Mutation runs mutago on the production files of the package in dir
// (relative to the project root), only the functions funcs unless nil. The
// target stays the package dir (#99). It writes report.json into the root.
// Each mutant runs all tests of the package, so its timeout is 1.5x their
// unmutated run, which mutago times first (Q56's factor): a timeout measured
// on the affected tests was too short for the package's (#309). The whole
// run stays under TODD_MUTATION_TIMEOUT.
func (Go) Mutation(dir string, funcs []string) (argv []string, reportFile string) {
	return mutagoArgv("--timeout-coefficient=1.5", dir, funcs), "report.json"
}

// DiffMutation is Mutation of only the lines `git diff HEAD` in the root
// changes; the root needs a git repo whose HEAD is the base (#361).
func (Go) DiffMutation(dir string) (argv []string, reportFile string) {
	return []string{"sh", "-c", mutagoRun, "sh", "--timeout-coefficient=1.5", "--git-diff-lines", "--git-diff-base=HEAD", "./" + filepath.ToSlash(dir)}, "report.json"
}

// MutantList lists the mutants Mutation would run, without running tests:
// `true` is each mutant's test, so every mutant lands under killed
// (research/one-pass-poc.md). ParseMutation reads the list.
func (Go) MutantList(dir string, funcs []string) (argv []string, reportFile string) {
	return mutagoArgv("--exec=true", dir, funcs), "report.json"
}

// mutagoArgv runs mutago with flag on the package in dir, only the
// functions funcs unless nil.
func mutagoArgv(flag, dir string, funcs []string) []string {
	argv := []string{"sh", "-c", mutagoRun, "sh", flag}
	if funcs != nil {
		argv = append(argv, "--match=^("+strings.Join(funcs, "|")+")$")
	}
	return append(argv, "./"+filepath.ToSlash(dir))
}

// report is the part of report.json todd reads.
type report struct{ Killed, Escaped, NotCovered []entry }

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
	var r report
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	return mutants(r.Killed), nil
}

// ParseSurvivors reads report.json: the escaped mutants and those on code
// no test ran.
func (Go) ParseSurvivors(data []byte) ([]lang.Mutant, error) {
	var r report
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	return mutants(r.Escaped, r.NotCovered), nil
}
