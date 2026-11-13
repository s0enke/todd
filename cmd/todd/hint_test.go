package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/judge"
)

// pass2 is a check log line for a pass-2 mutant (mutation's metrics line).
func pass2(file string, line int, id, pkg, test string, ms int) string {
	return fmt.Sprintf(`{"msg":"pass 2 mutant","file":%q,"line":%d,"mutator":"branch/if","id":%q,"package":%q,"test":%q,"ms":%d}`+"\n", file, line, id, pkg, test, ms)
}

// An allow tells the agent its cause and where the tests are (#173). When
// the check ran pass 2, it also lists those mutants, costliest first, and
// says a unit test in their own package would catch them in pass 1 (#250).
func TestAllowContext(t *testing.T) {
	v := judge.Verdict{Verdict: "allow", Cause: "refactor", After: "green"}
	for _, c := range []struct {
		name, log, want string
	}{
		{"no pass 2", `{"msg":"tool run","ms":5}` + "\n", "todd allow: refactor · after: green"},
		{"pass 2, costliest first", pass2("a/a.go", 3, "a", "", "", 2000) + `{"msg":"tool run","ms":5}` + "\n" + pass2("b/b.go", 7, "b", "example.com/m", "TestB", 480000),
			"todd allow: refactor · after: green\n" +
				"todd: 2 mutant(s) needed pass 2 (8m2s): their own package's tests miss them.\n" +
				"  b/b.go:7 branch/if: caught by TestB (example.com/m, 8m0s)\n" +
				"  a/a.go:3 branch/if: no test catches it (2s)\n" +
				"A unit test in the mutant's own package would catch it in pass 1, in seconds."},
		{"the same mutant twice", pass2("a/a.go", 3, "a", "example.com/m", "TestA", 3000) + pass2("a/a.go", 3, "a", "", "", 1000),
			"todd allow: refactor · after: green\n" +
				"todd: 1 mutant(s) needed pass 2 (4s): their own package's tests miss them.\n" +
				"  a/a.go:3 branch/if: caught by TestA (example.com/m, 4s)\n" +
				"A unit test in the mutant's own package would catch it in pass 1, in seconds."},
		{"two mutants on one line", pass2("a/a.go", 3, "a1", "example.com/m", "TestA", 3000) + pass2("a/a.go", 3, "a2", "", "", 1000),
			"todd allow: refactor · after: green\n" +
				"todd: 2 mutant(s) needed pass 2 (4s): their own package's tests miss them.\n" +
				"  a/a.go:3 branch/if: caught by TestA (example.com/m, 3s)\n" +
				"  a/a.go:3 branch/if: no test catches it (1s)\n" +
				"A unit test in the mutant's own package would catch it in pass 1, in seconds."},
		{"a torn last line", pass2("a/a.go", 3, "a", "", "", 1000) + `{"msg":"pass 2 mu`,
			"todd allow: refactor · after: green\n" +
				"todd: 1 mutant(s) needed pass 2 (1s): their own package's tests miss them.\n" +
				"  a/a.go:3 branch/if: no test catches it (1s)\n" +
				"A unit test in the mutant's own package would catch it in pass 1, in seconds."},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := allowContext(v, []byte(c.log)); got != c.want {
				t.Errorf("got\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}

// The list keeps the ten costliest; a line counts the rest, if any.
func TestAllowContextCapped(t *testing.T) {
	var log string
	for i := 1; i <= 12; i++ {
		log += pass2("a/a.go", i, "", "", "", i*1000)
		got := allowContext(judge.Verdict{Cause: "refactor", After: "green"}, []byte(log))
		if i == 10 && strings.Contains(got, "more") {
			t.Errorf("ten mutants: got\n%s\nwant no line for more", got)
		}
		if i == 11 && !strings.Contains(got, "  … and 1 more\n") {
			t.Errorf("eleven mutants: got\n%s\nwant 1 more", got)
		}
		if i == 12 && (!strings.Contains(got, "  a/a.go:12 ") || !strings.Contains(got, "  a/a.go:3 ") || strings.Contains(got, "  a/a.go:2 ") || !strings.Contains(got, "  … and 2 more\n")) {
			t.Errorf("twelve mutants: got\n%s\nwant lines 12 down to 3, and 2 more", got)
		}
	}
}
