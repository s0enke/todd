package golang

import (
	"maps"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// TestIDs is each test's id for the detection map (#656, Q94): a hash of
// the test's code and of what every test of its package shares, the
// package's other test code (pkg: helpers, TestMain, vars, skeleton,
// imports) and the test-only packages it imports (Q93). Shapes leave out
// comments and formatting, so these change no id. A subtest has its
// test's id. pkg and testOnly come in a fixed order.
func (Go) TestIDs(pkg, testOnly []lang.Shape) map[string]string {
	var shared strings.Builder
	tests := map[string]string{}
	for i, s := range slices.Concat(pkg, testOnly) {
		shared.WriteString(s.Skeleton + "\n" + s.Imports + "\n")
		for _, key := range slices.Sorted(maps.Keys(s.Funcs)) {
			if i < len(pkg) && isTestKey(key) {
				tests[key] = s.Funcs[key].Body
				continue
			}
			shared.WriteString(key + " " + s.Funcs[key].Body + "\n")
		}
	}
	ids := map[string]string{}
	for name, body := range tests {
		ids[name] = hash([]byte(shared.String() + body))
	}
	return ids
}

// isTestKey: a Shape key go test runs as a test, as isTest.
func isTestKey(key string) bool {
	return strings.HasPrefix(key, "Test") && key != "TestMain" && !strings.Contains(key, ".")
}
