package golang

import "testing"

// Deleting a test file deletes its free comments with it: a copyright
// header is no other change there, a //go: directive is (#1538). A free
// comment removed from a file that stays is still other.
func TestTestFileEditFreeCommentRemoved(t *testing.T) {
	const rest = "package calc\n\nimport \"testing\"\n\nfunc TestSub(t *testing.T) {}\n"
	for _, c := range []struct {
		name, old, new string
		other          bool
	}{
		{"a deleted file's header", "// Copyright 2026 someone.\n\n" + rest, "", false},
		{"a deleted file's build constraint", "//go:build linux\n\n" + rest, "", true},
		{"a header removed from a file that stays", "// Copyright 2026 someone.\n\n" + rest, rest, true},
	} {
		e, err := Go{}.TestFileEdit([]byte(c.old), []byte(c.new))
		if err != nil || e.Other != c.other {
			t.Errorf("%s: got other %v (%v), want %v", c.name, e.Other, err, c.other)
		}
	}
}
