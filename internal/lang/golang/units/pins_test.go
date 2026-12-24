package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// A unit runs its test alone: each level of the name matches as a whole,
// and its special characters are no regular expression.
func TestRunPatternMatchesEachLevelExactly(t *testing.T) {
	if got, want := runPattern("TestA/x.y"), `^TestA$/^x\.y$`; got != want {
		t.Errorf("runPattern = %q, want %q", got, want)
	}
}

// The data sets of a test are its direct subtests, sorted, whatever other
// tests ran beside them. There are many names, since a map gives a few of
// them in the wanted order by chance.
func TestDirectSortsTheDataSetsOfOneTest(t *testing.T) {
	names := map[string]bool{"TestA": true, "TestA/00/nested": true, "TestA/a/b": true}
	var want []string
	for i := range 20 {
		set := fmt.Sprintf("TestA/%02d", i)
		names[set] = true
		names[fmt.Sprintf("TestB/%02d", i)] = true
		want = append(want, set)
	}
	want = append(want, "TestA/a/b") // no TestA/a ran: one level

	if got := direct("TestA", names); !slices.Equal(got, want) {
		t.Errorf("direct = %q, want %q", got, want)
	}
}

// A test binary runs in its package's folder, as under go test: tests read
// their testdata from there.
func TestRanRunsInThePackagesFolder(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "only-here"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	u := &unit{Package: "example.com/a", Test: "TestA", dir: dir, binary: script(t, "test -e only-here")}

	_ = ran(u, filepath.Join(t.TempDir(), "cov"), "1m", nil) // no counters: reading them fails after the run

	if u.Failed {
		t.Error("the test binary did not run in the unit's folder")
	}
}

// Only a test that started counts as run: a result line alone, as a test
// prints it that shows another run's output, names no data set.
func TestRanCountsStartedTestsOnly(t *testing.T) {
	bin := script(t, "echo '=== RUN   TestA'\necho '=== RUN   TestA/ran'\necho '--- PASS: TestA/x (0.00s)'")
	u := &unit{Package: "example.com/a", Test: "TestA", dir: t.TempDir(), binary: bin}

	_ = ran(u, filepath.Join(t.TempDir(), "cov"), "1m", nil) // no counters: reading them fails after the run

	if u.gone || !slices.Equal(u.sets, []string{"TestA/ran"}) {
		t.Errorf("gone %v, data sets %q; want TestA run with the data set TestA/ran", u.gone, u.sets)
	}
}

// script is a shell script that stands in for a test binary.
func script(t *testing.T, body string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "a.test")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}
