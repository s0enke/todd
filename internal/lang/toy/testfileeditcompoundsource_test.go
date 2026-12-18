package toy

import "testing"

// Only a plain source line is toy's import in a new or deleted test file: a
// line that also runs a command, though it starts as one and ends in .toy,
// is still other (roborev 1585 F1, #1538).
func TestTestFileEditNewFileCompoundSourceLine(t *testing.T) {
	const test = "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
	for _, line := range []string{
		". ./calc.toy; sum >/dev/null; . ./calc.toy\n",
		". ./calc.toy && add_impl 1 1 # .toy\n",
		". ./$(sum).toy\n",
	} {
		for name, edit := range map[string][2]string{"new": {"", line + test}, "deleted": {line + test, ""}} {
			if e, err := (Toy{}).TestFileEdit([]byte(edit[0]), []byte(edit[1])); err != nil || !e.Other {
				t.Errorf("%s file with %q: got other %v (%v), want other", name, line, e.Other, err)
			}
		}
	}
}
