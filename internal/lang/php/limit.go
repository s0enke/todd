package php

import (
	"regexp"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// TestCommand runs Codeception and prints only its JUnit report, from a
// fresh file: a parse error writes none. Codeception's own output goes to
// stderr. todd's watchdog stops a run at the timeout, so the limit goes
// unused (Q84).
func (p PHP) TestCommand(time.Duration) []string {
	return []string{"sh", "-c", `f=$(mktemp) && vendor/bin/codecept run --no-colors --xml "$f" "$1" >&2; cat "$f"; rm -f "$f"`, "sh", p.Suites}
}

// NamedTestsCommand is TestCommand for only the test methods of these
// names, in any class.
func (p PHP) NamedTestsCommand(_ time.Duration, tests []string) []string {
	var alts []string
	for _, name := range tests {
		alts = append(alts, regexp.QuoteMeta(name))
	}
	return p.codecept(`:(?:` + strings.Join(alts, "|") + `)(?: |$)`)
}

// UnitsCommand is TestCommand for only these units: a test method by its
// class, or the whole class if Test is "".
func (p PHP) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return p.codecept(unitsFilter(units))
}

// Units runs the units (all if only is nil) in one Codeception run with
// coverage (coverageDriver): php-code-coverage records which test ran each
// line. It prints a tar of the JUnit report, the coverage XML per file and
// the project root as the run saw it. ponytail: vendor/ and tests/ are
// hardcoded as no code.
func (p PHP) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	argv := []string{"sh", "-c", coverageDriver + `d=$(mktemp -d) && php $covopts vendor/bin/codecept run --no-colors --xml "$d/junit.xml" ` +
		`-o 'coverage: {enabled: true, include: ["./*"], exclude: ["vendor/*", "tests/*"]}' --coverage-phpunit "$d/cov" "$@" >&2; ` +
		`pwd > "$d/root"; tar -C "$d" -cf - .; rm -rf "$d"`, "sh"}
	if only != nil {
		argv = append(argv, p.Suites+":/"+unitsFilter(only)+"/")
	} else {
		argv = append(argv, p.Suites)
	}
	return &lang.Analysis{Argv: argv}
}
