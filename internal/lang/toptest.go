package lang

import "strings"

// TopTest is the top-level test of a unit's test name (#1279). Core cuts
// a unit's name at "/" in several places, so every adapter names a subtest
// with "/" between the levels, as go test's JSON does.
func TopTest(test string) string {
	top, _, _ := strings.Cut(test, "/")
	return top
}
