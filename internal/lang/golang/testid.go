package golang

import (
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/s0enke/todd/internal/lang"
)

// TestIDs is each test's id for the detection map (#656, Q94): a hash of
// the test's code and of what every test of its package shares, the
// package's other test code (pkg: helpers, TestMain, vars, skeleton,
// imports) and the test-only packages it imports (Q93). Shapes leave out
// comments and formatting, so these change no id, but keep the expected
// output of an Example. A test is what go test runs as one: a Test,
// Benchmark, Fuzz or Example function. A subtest has its test's id. Tests of
// one name (in p and p_test) share an id, which hashes them all. pkg and
// testOnly come in a fixed order.
func (Go) TestIDs(pkg, testOnly []lang.Shape) map[string]string {
	var shared strings.Builder
	tests := map[string]string{}
	for i, s := range slices.Concat(pkg, testOnly) {
		shared.WriteString(s.Skeleton + "\n" + s.Imports + "\n")
		for _, key := range slices.Sorted(maps.Keys(s.Funcs)) {
			if i < len(pkg) && isUnitKey(key) {
				tests[key] += s.Funcs[key].Body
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

// isUnitKey: a Shape key with a test id: a function that go test runs or,
// for an Example without an output comment, only compiles. go test's rule: no
// method, not TestMain, a prefix, then nothing or no lower-case letter
// (Testdata is no test).
func isUnitKey(key string) bool {
	if key == "TestMain" || strings.Contains(key, ".") {
		return false
	}
	for _, prefix := range []string{"Test", "Benchmark", "Fuzz", "Example"} {
		rest, ok := strings.CutPrefix(key, prefix)
		r, _ := utf8.DecodeRuneInString(rest)
		if ok && !unicode.IsLower(r) {
			return true
		}
	}
	return false
}
