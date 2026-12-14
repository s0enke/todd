package lang

import "strings"

// TopTest is the top-level test of a unit's test name: go test's JSON
// names a subtest with "/" between the levels (#1279).
func TopTest(test string) string {
	top, _, _ := strings.Cut(test, "/")
	return top
}
