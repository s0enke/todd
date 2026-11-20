package php

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

// A mutation run of some tests credits the lines only a data provider ran
// to the tests using it (#857): providers.php's credit, quoted for sh, on
// the coverage XML between their coverage run and Infection's. The named
// tests' suites and filter, the dir, the suites and the limit follow.
func TestTestsMutationCreditsProviders(t *testing.T) {
	p := PHP{Suites: "unit"}
	argv, _ := p.TestsMutation("src", nil, []string{"testAdds"}, 30*time.Second)

	named := p.NamedTestsCommand(0, []string{"testAdds"})
	credit := `php $covopts -r '` + strings.ReplaceAll(strings.TrimPrefix(providersScript, "<?php\n"), "'", `'\''`) + `' -- credit "$2" "$c/coverage-xml" >&2 || exit $?` + "\n"
	run := `infection "$@" --coverage=.todd-coverage --skip-initial-tests --with-uncovered || infection "$1" "$2" "" --with-uncovered || exit $?`
	want := []string{"sh", "-c", infectionFunc + testsCoverage + credit + run + infectionReport, "sh", named[len(named)-1], "src", "unit", `, "timeout": 30`}
	if !reflect.DeepEqual(argv, want) {
		t.Errorf("argv %q\nwant %q", argv, want)
	}
}
