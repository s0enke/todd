package vcstest

import "testing"

// The in-memory adapter gives each contract row git's answer (#1666).
func TestContract(t *testing.T) {
	for _, r := range Rows {
		t.Run(r.Name, func(t *testing.T) {
			m := Memory{T: t, Top: "/repo", Files: append(append([]string{}, r.State.Tracked...), r.State.Untracked...), NoRepo: r.State.NoRepo}
			if err := r.Check(m, "/repo"); err != nil {
				t.Error(err)
			}
		})
	}
}
