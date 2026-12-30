package judge

import "testing"

// With mutants off, an allowed test edit after which the tests are green says
// what no mutant checked (#2261). Each other verdict stays as it is.
func TestUnmutated(t *testing.T) {
	const changed = "mutants off: not checked if this edit weakens a test"
	const added = "mutants off: not checked if the new test detects anything new"
	for _, tc := range []struct {
		name string
		v    Verdict
		adds bool
		want string
	}{
		{"a changed test", Verdict{Verdict: "allow", Cause: "refactor", After: "green"}, false, changed},
		{"an added test", Verdict{Verdict: "allow", Cause: "refactor", After: "green"}, true, added},
		{"from red", Verdict{Verdict: "allow", Cause: "red", After: "green"}, false, changed},
		{"still red", Verdict{Verdict: "allow", Cause: "red", After: "red"}, false, ""},
		{"a deny", Denied("over-implemented", "no test detects it"), false, "no test detects it"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := tc.v
			want.Reason = tc.want

			if got := tc.v.Unmutated(tc.adds); got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}
