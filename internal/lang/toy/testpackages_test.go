package toy

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

// toy's testing helper (#629, #1684), as Go's: a dir whose non-test files
// hold the line "#toy:testing" (toy's import of testing) is test code,
// unless a production file sources one of its files, also through other
// files. A dir only tests source that lacks the line is production.
func TestParseTestPackages(t *testing.T) {
	helper := "#toy:testing\nseed() {\n\techo 1\n}\n"
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"only tests source the helper", map[string]string{
			"calc.toy":            "add() {\n\t:\n}\n",
			"calc_test.toy":       ". ./fixture/fixture.toy\ntest_add() {\n\t:\n}\n",
			"fixture/fixture.toy": helper,
			"plain/plain.toy":     "two() {\n\t:\n}\n",
		}, []string{"fixture"}},
		{"a production file sources it, through another", map[string]string{
			"calc.toy":            ". ./mid/mid.toy\nadd() {\n\t:\n}\n",
			"mid/mid.toy":         ". ./fixture/fixture.toy\n",
			"fixture/fixture.toy": helper,
		}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, content := range tc.files {
				path := filepath.Join(dir, name)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			argv := Toy{}.DepsCommand()
			cmd := exec.Command(argv[0], argv[1:]...)
			cmd.Dir = dir
			stdout, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}

			got, err := Toy{}.ParseTestPackages(stdout)

			if err != nil || !slices.Equal(got, tc.want) {
				t.Errorf("got %q (%v), want %q", got, err, tc.want)
			}
		})
	}
}

// The records ParseTestPackages reads: a helper a production file sources
// through another file is production, one only a test sources is not.
func TestParseTestPackagesRecords(t *testing.T) {
	for _, tc := range []struct {
		name, stdout string
		want         []string
	}{
		{"sourced through another file", "built\tcalc.toy\nsources\tcalc.toy\tmid/mid.toy\nbuilt\tmid/mid.toy\nsources\tmid/mid.toy\tfixture/fixture.toy\nbuilt\tfixture/fixture.toy\ntesting\tfixture/fixture.toy\n", nil},
		{"sourced by a test", "built\tcalc.toy\ncalc_test.toy\nsources\tcalc_test.toy\tfixture/fixture.toy\nbuilt\tfixture/fixture.toy\ntesting\tfixture/fixture.toy\n", []string{"fixture"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Toy{}.ParseTestPackages([]byte(tc.stdout))
			if err != nil || !slices.Equal(got, tc.want) {
				t.Errorf("got %q (%v), want %q", got, err, tc.want)
			}
		})
	}
}
