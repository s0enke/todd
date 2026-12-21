package toy

import "testing"

// A dir is a package, as in Go: once a production file sources one file of
// a marked dir, each of its files is production, and what any of them
// sources is too (#1684, roborev 2674).
func TestParseTestPackagesWholeDir(t *testing.T) {
	stdout := "built\tcalc.toy\nsources\tcalc.toy\tfixture/a.toy\n" +
		"built\tfixture/a.toy\ntesting\tfixture/a.toy\n" +
		"built\tfixture/b.toy\nsources\tfixture/b.toy\tdeep/deep.toy\n" +
		"built\tdeep/deep.toy\ntesting\tdeep/deep.toy\n"

	got, err := Toy{}.ParseTestPackages([]byte(stdout))

	if err != nil || len(got) != 0 {
		t.Errorf("got %q (%v), want none", got, err)
	}
}
