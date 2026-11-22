package php

import (
	"reflect"
	"testing"
	"time"
)

// A diff-mode run of some tests (#492) runs Infection on their coverage
// with the diff flags. If that fails or writes no log, as when they ran no
// line of the diff, the run of the whole dir with all tests stands in, as
// TestsMutation's does, with no diff flag.
func TestTestsDiffMutationFallsBackToTheWholeDir(t *testing.T) {
	p := PHP{Suites: "unit"}

	argv, report := p.TestsDiffMutation("src", []string{"testAdds"}, 30*time.Second)

	want, wantReport := p.testsMutation("src", []string{"testAdds"}, 30*time.Second,
		`infection "$@" --coverage=.todd-coverage --skip-initial-tests --with-uncovered && [ -f .todd-infection.log ] || infection "$1" "$2" "" --with-uncovered || exit $?`)
	if want = append(want, "--git-diff-lines", "--git-diff-base=HEAD"); !reflect.DeepEqual(argv, want) || report != wantReport {
		t.Errorf("argv %q, report %q\nwant %q, %q", argv, report, want, wantReport)
	}
}
