package main

import "testing"

// A switched file on the disk of the copy carries its own variable (#1740),
// so a test that copies only that file builds it: each toddMutant the
// planner wrote reads the file's variable, declared at the file's end from
// imports the file's own names cannot meet, and no line of the file moves.
func TestOwnVar(t *testing.T) {
	src := "package calc // calc\n\nimport \"os\"\n\nfunc F(a int) bool {\n\tif toddMutant == 1 {\n\t\treturn false\n\t}\n\treturn func() bool {\n\t\tswitch toddMutant {\n\t\tcase 2:\n\t\t\treturn true\n\t\t}\n\t\treturn a == os.Getpid()\n\t}()\n}\n"

	got := ownVar([]byte(src), "toddMutantX")

	want := "package calc; import (toddos \"os\"; toddstrconv \"strconv\") // calc\n\nimport \"os\"\n\nfunc F(a int) bool {\n\tif toddMutantX == 1 {\n\t\treturn false\n\t}\n\treturn func() bool {\n\t\tswitch toddMutantX {\n\t\tcase 2:\n\t\t\treturn true\n\t\t}\n\t\treturn a == os.Getpid()\n\t}()\n}\n\nvar toddMutantX, _ = toddstrconv.Atoi(toddos.Getenv(\"TODD_MUTANT\"))\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
