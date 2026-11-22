package php

import (
	"reflect"
	"testing"
	"time"
)

// A diff-mode run of some tests (#492) has the diff flags on both its
// Infection runs: on the tests' coverage, and on the stand-in run of all
// tests when Infection refuses that coverage, so neither mutates the whole
// dir. Both run in the one base repo the cycle builds around the command.
func TestTestsDiffMutationKeepsTheDiffOnItsStandIn(t *testing.T) {
	p := PHP{Suites: "unit"}

	argv, report := p.TestsDiffMutation("src", []string{"testAdds"}, 30*time.Second)

	want, wantReport := p.testsMutation("src", []string{"testAdds"}, 30*time.Second,
		`infection "$@" --coverage=.todd-coverage --skip-initial-tests --with-uncovered || { d=$1 s=$2; shift 3; infection "$d" "$s" "" --with-uncovered "$@"; } || exit $?`)
	if want = append(want, "--git-diff-lines", "--git-diff-base=HEAD"); !reflect.DeepEqual(argv, want) || report != wantReport {
		t.Errorf("argv %q, report %q\nwant %q, %q", argv, report, want, wantReport)
	}
}
