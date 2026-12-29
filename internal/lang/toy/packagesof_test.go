package toy

import (
	"maps"
	"testing"
)

// PackagesOf names the dir of each file that a build compiles (#2201). A
// build-ignored file that one of them sources, also through other ignored
// files, has the dir of the first file, in sorted order, that sources it.
func TestPackagesOf(t *testing.T) {
	stdout := []byte("built\tz/z.toy\n" +
		"sources\tz/z.toy\tgen/one.toy\n" +
		"built\tapp/app.toy\n" +
		"testing\tapp/app.toy\n" +
		"sources\tapp/app.toy\tz/z.toy\n" +
		"sources\tapp/app.toy\tgen/one.toy\n" +
		"sources\tgen/one.toy\tgen/two.toy\n" +
		"sources\tgen/two.toy\tgen/one.toy\n" +
		"sources\tgen/alone.toy\tgen/last.toy\n" +
		"lib/lib_test.toy\n" +
		"sources\tlib/lib_test.toy\tgen/help.toy\n" +
		"sources\tlib/lib_test.toy\tgen/more.toy\n" +
		"root.toy_test.toy\n")
	want := map[string]string{
		"gen/more.toy":      "lib",
		"z/z.toy":           "z",
		"app/app.toy":       "app",
		"lib/lib_test.toy":  "lib",
		"root.toy_test.toy": ".",
		"gen/one.toy":       "app",
		"gen/two.toy":       "app",
		"gen/help.toy":      "lib",
	}
	files := []string{"gen/alone.toy", "gen/last.toy", "ignored.toy"}
	for f := range want {
		files = append(files, f)
	}

	got, err := Toy{}.PackagesOf(stdout, files)

	if err != nil || !maps.Equal(got, want) {
		t.Errorf("PackagesOf = %v, %v; want %v", got, err, want)
	}
}

// The listing keeps the spelling of a sourced path; the asked files have the
// clean one, and so do the files that source others.
func TestPackagesOfAnUncleanSourcedPath(t *testing.T) {
	stdout := []byte("built\tapp/app.toy\n" +
		"sources\tapp/app.toy\tgen/./one.toy\n" +
		"sources\tgen/one.toy\tapp/../gen/two.toy\n")
	want := map[string]string{"gen/one.toy": "app", "gen/two.toy": "app"}

	got, err := Toy{}.PackagesOf(stdout, []string{"gen/one.toy", "gen/two.toy"})

	if err != nil || !maps.Equal(got, want) {
		t.Errorf("PackagesOf = %v, %v; want %v", got, err, want)
	}
}

// Only the asked files are in the answer.
func TestPackagesOfOnlyTheAskedFiles(t *testing.T) {
	got, err := Toy{}.PackagesOf([]byte("built\ta.toy\nbuilt\tb.toy\n"), []string{"a.toy"})

	if err != nil || !maps.Equal(got, map[string]string{"a.toy": "."}) {
		t.Errorf("PackagesOf = %v, %v; want only a.toy", got, err)
	}
}
