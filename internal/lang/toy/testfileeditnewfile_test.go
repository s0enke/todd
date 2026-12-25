package toy

import "testing"

// A source line ". ./<path>.toy" is toy's import (DepsCommand). In the edit
// that creates or deletes a test file it is no other change, as Go's package
// clause and imports are not (#1196): each test runs in a subshell that
// sources its own file only (runs.go), so the line reaches no old test
// (#1538). Added to an old file, it stays other; one that leaves an old file
// is no other change, as Go's import that leaves with its test (#484, #1957).
func TestTestFileEditNewFileSourceLine(t *testing.T) {
	const file = ". ./calc.toy\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
	for _, c := range []struct {
		name, old, new string
		other          bool
	}{
		{"a new file", "", file, false},
		{"a deleted file", file, "", false},
		{"added to an old file", "test_a() {\n\t:\n}\n", "test_a() {\n\t:\n}\n" + file, true},
		{"removed from an old file", "test_a() {\n\t:\n}\n" + file, "test_a() {\n\t:\n}\n", false},
		{"a new file with a command", "", "echo hi\n" + file, true},
		{"a deleted file with a command", "echo hi\n" + file, "", true},
	} {
		e, err := Toy{}.TestFileEdit([]byte(c.old), []byte(c.new))
		if err != nil || e.Other != c.other || len(e.Added) > 0 || len(e.Decls) > 0 || len(e.Helpers) > 0 {
			t.Errorf("%s: got %+v (%v), want other %v and nothing else", c.name, e, err, c.other)
		}
	}
}
