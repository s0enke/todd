package result

import (
	"slices"
	"testing"
)

// testRuns are the runs in log that run tests, in order: runs without the
// package listings. A listing runs no test, and a wide coverage run is
// followed by one (#1767).
func testRuns(t *testing.T, log string) []string {
	t.Helper()
	return slices.DeleteFunc(runs(t, log), func(run string) bool { return run == "deps" })
}
