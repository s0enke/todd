//go:build php

package php

import (
	"archive/tar"
	"bytes"
	"cmp"
	"maps"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// A test method's time is the sum of its data sets' (#477): it is one unit,
// and UnitsLimit sizes its run by it.
func TestUnitTimeSumsDataSets(t *testing.T) {
	junit := `<testsuites><testsuite>` +
		`<testcase name="testAdds with data set #0" class="Tests\Unit\CalcTest" time="0.25"/>` +
		`<testcase name="testAdds with data set #1" class="Tests\Unit\CalcTest" time="0.5"/>` +
		`</testsuite></testsuites>`
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	err := w.WriteHeader(&tar.Header{Name: "junit.xml", Mode: 0o644, Size: int64(len(junit))})
	if err == nil {
		_, err = w.Write([]byte(junit))
	}
	if err = cmp.Or(err, w.Close()); err != nil {
		t.Fatal(err)
	}

	m, err := PHP{}.ParseUnits(b.Bytes())

	if err != nil || len(m.Units) != 1 || m.Units[0].Elapsed != 750*time.Millisecond {
		t.Errorf("got %+v, %v; want one unit of 750ms", m.Units, err)
	}
}

// Codeception 5 runs only the units or the named test methods asked for: a
// method by its class, a whole class, a name in any class. A name is not a
// prefix of another (testAdds, testAddsMore). Real Codeception, in the php
// compose service (make corpus-php).
func TestRunsOnly(t *testing.T) {
	calc, other := `Tests\Unit\CalcTest`, `Tests\Unit\OtherTest`
	for _, c := range []struct {
		name string
		argv []string
		want [][2]string
	}{
		{"unit", PHP{}.UnitsCommand("1m", []lang.Unit{{Package: calc, Test: "testAdds"}}),
			[][2]string{{calc, "testAdds"}}},
		{"unit and class", PHP{}.UnitsCommand("1m", []lang.Unit{{Package: calc, Test: "testAdds"}, {Package: other}}),
			[][2]string{{calc, "testAdds"}, {other, "testAdds"}, {other, "testZero"}}},
		{"units none", PHP{}.UnitsCommand("1m", []lang.Unit{}), nil},
		{"named", PHP{}.NamedTestsCommand("1m", []string{"testAdds"}),
			[][2]string{{calc, "testAdds"}, {other, "testAdds"}}},
		{"named none", PHP{}.NamedTestsCommand("1m", nil), nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.CopyFS(dir, os.DirFS("testdata/units")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("/opt/todd-php/vendor", dir+"/vendor"); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(c.argv[0], c.argv[1:]...)
			cmd.Dir = dir
			stdout, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			got := slices.SortedFunc(maps.Keys((PHP{}).UnitResults(stdout)), func(a, b [2]string) int {
				return cmp.Compare(a[0]+":"+a[1], b[0]+":"+b[1])
			})
			if !slices.Equal(got, c.want) {
				t.Errorf("ran %v, want %v", got, c.want)
			}
		})
	}
}

// One Codeception run with Xdebug maps each unit to the lines it ran, by
// path from the project root, and how long it ran. A failing unit keeps its
// lines and is marked failed. A test method with data sets is one unit, as
// coverage names it. With only, just those units run.
func TestUnits(t *testing.T) {
	calc := `Tests\Unit\CalcTest`
	adds := lang.Unit{Package: calc, Test: "testAdds", Ran: []lang.Block{{File: "src/Calc.php", From: 8, To: 8}}}
	multiplies := lang.Unit{Package: calc, Test: "testMultiplies", Ran: []lang.Block{{File: "src/Calc.php", From: 21, To: 21}}}
	fails := lang.Unit{Package: calc, Test: "testSubFails", Failed: true,
		Ran: []lang.Block{{File: "src/Calc.php", From: 13, To: 13}, {File: "src/Calc.php", From: 16, To: 16}}}
	for _, c := range []struct {
		name string
		only []lang.Unit
		want []lang.Unit
	}{
		{"all", nil, []lang.Unit{adds, multiplies, fails}},
		{"only", []lang.Unit{{Package: calc, Test: "testAdds"}}, []lang.Unit{adds}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.CopyFS(dir, os.DirFS("testdata/coverage")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("/opt/todd-php/vendor", dir+"/vendor"); err != nil {
				t.Fatal(err)
			}
			a := PHP{}.Units("1m", c.only)
			cmd := exec.Command(a.Argv[0], a.Argv[1:]...)
			cmd.Dir = dir
			stdout, _ := cmd.Output() // a failing test fails the run

			m, err := PHP{}.ParseUnits(stdout)

			for i, u := range m.Units {
				if u.Elapsed <= 0 {
					t.Errorf("%s: no time, want how long it ran (UnitsLimit needs it)", u.Test)
				}
				m.Units[i].Elapsed = 0 // varies
			}
			if err != nil || !reflect.DeepEqual(m.Units, c.want) {
				t.Errorf("got %+v, %v\nwant %+v", m.Units, err, c.want)
			}
		})
	}
}

// A unit's package is its test class; the map names the class's file from
// the project root, where a test file edit finds its units (#285). A dir
// holds many classes, a file one.
func TestUnitsPackages(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/coverage")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/opt/todd-php/vendor", dir+"/vendor"); err != nil {
		t.Fatal(err)
	}
	a := PHP{}.Units("1m", nil)
	cmd := exec.Command(a.Argv[0], a.Argv[1:]...)
	cmd.Dir = dir
	stdout, _ := cmd.Output() // a failing test fails the run

	m, err := PHP{}.ParseUnits(stdout)

	if want := map[string]string{`Tests\Unit\CalcTest`: "tests/Unit/CalcTest.php"}; err != nil || !reflect.DeepEqual(m.Packages, want) {
		t.Errorf("got %v, %v, want %v", m.Packages, err, want)
	}
}
