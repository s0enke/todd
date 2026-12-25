package cycle

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/golang"
)

// An edit that creates the file again, with another import than at the last
// green, is not back, though the adapter reports nothing beside the tests:
// it takes nothing away, so no import leaves with its test (#1957).
func TestBackToAFileCreatedAgainWithAnotherImport(t *testing.T) {
	const a = "test_a() {\nassert 1\n}\n"
	if BackTo(importing{}, []byte(". ./a.toy\n"+a), nil, []byte(". ./b.toy\n"+a)) {
		t.Error("got true, want false")
	}
}

// A Go edit that only adds the import a new test lacked takes nothing back
// (#1957): the test would pass with no red before it.
func TestBackToAnImportThatComesIn(t *testing.T) {
	const (
		clause = "package calc\n\n"
		tests  = "import \"testing\"\n\nfunc TestB(t *testing.T) { t.Log(strconv.Itoa(1)) }\n"
	)
	if BackTo(golang.Go{}, nil, []byte(clause+tests), []byte(clause+"import \"strconv\"\n"+tests)) {
		t.Error("got true, want false")
	}
}
