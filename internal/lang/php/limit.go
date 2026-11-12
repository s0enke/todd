package php

import (
	"regexp"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// TestCommand is TestCommand with the limit a duration (Q84).
func (p PHP) TestCommand(time.Duration) []string {
	return []string{"sh", "-c", `f=$(mktemp) && vendor/bin/codecept run --no-colors --xml "$f" "$1" >&2; cat "$f"; rm -f "$f"`, "sh", p.Suites}
}

// NamedTestsCommand is NamedTestsCommand with the limit a duration.
func (p PHP) NamedTestsCommand(_ time.Duration, tests []string) []string {
	var alts []string
	for _, name := range tests {
		alts = append(alts, regexp.QuoteMeta(name))
	}
	return p.codecept(`:(?:` + strings.Join(alts, "|") + `)(?: |$)`)
}

// UnitsCommand is UnitsCommand with a limit per call.
func (p PHP) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return p.codecept(unitsFilter(units))
}

// Units is Units with the limit a duration.
func (p PHP) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	argv := []string{"sh", "-c", `d=$(mktemp -d) && XDEBUG_MODE=coverage vendor/bin/codecept run --no-colors --xml "$d/junit.xml" ` + `-o 'coverage: {enabled: true, include: ["./*"], exclude: ["vendor/*", "tests/*"]}' --coverage-phpunit "$d/cov" "$@" >&2; ` + `pwd > "$d/root"; tar -C "$d" -cf - .; rm -rf "$d"`, "sh"}
	if only != nil {
		argv = append(argv, p.Suites+":/"+unitsFilter(only)+"/")
	} else {
		argv = append(argv, p.Suites)
	}
	return &lang.Analysis{Argv: argv}
}
