package golang

import (
	"os"
	"strings"
	"testing"
	"time"
)

// Before mutago, todd's wrapper runs once on a production file of the
// package, unmutated, under every limit (#754): the tests must pass (exit
// 1, escaped). A wrapper that fails there would make every mutant
// unconfirmed, so the run stops, naming the package.
func TestWrapperSelfCheck(t *testing.T) {
	root, ran := wrapperGo(t)
	argv, _ := Go{}.TestsMutation("calc", nil, []string{"TestAdd"}, time.Second)

	code, out := runWrapped(t, root, argv, "FAKE_TESTS=exit 1")

	if _, err := os.Stat(ran); code == 0 || err == nil || !strings.Contains(out, "todd: the mutation wrapper fails on the unmutated tests of ./calc") {
		t.Errorf("failing unmutated tests: exit %d, mutago ran: %v; want the self-check to stop the run naming ./calc\n%s", code, err == nil, out)
	}
}
