package vcstest

import "testing"

// The id "" names no commit: a repo without an earlier commit delivers
// nothing from it or to it (#1816).
func TestMemoryDeliveredWithoutAnID(t *testing.T) {
	m := Memory{T: t, Top: "/repo", HeadID: "head", AtHead: map[string]string{"a.go": "a\n", "gone.go": "g\n"}, OnDisk: map[string]string{"a.go": "a\n"}}
	for _, ids := range [][2]string{{"", "head"}, {"head", ""}} {
		if got := m.Delivered("/repo", ids[0], ids[1]); len(got) != 0 {
			t.Errorf("Delivered from %q to %q = %q, want none", ids[0], ids[1], got)
		}
	}
}
