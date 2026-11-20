//go:build php

package php

import (
	"os"
	"os/exec"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// usesFixture is testdata/uses in a temp dir, with the image's vendor
// linked in.
func usesFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/uses")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/opt/todd-php/vendor", dir+"/vendor"); err != nil {
		t.Fatal(err)
	}
	return dir
}

func calcLine(n int) lang.Line { return lang.Line{File: "src/Calc.php", Line: n} }

// A class constant or property default stands for the lines using it (#856):
// through self::, static:: and parent::, $this->, and another constant's
// value; a test method using it names that test, a declaration nothing
// uses has neither. What the parser cannot tell is left out: a member read
// through an expression ($c->open), a use in setUp (NAMED), and any line
// that is no such declaration.
func TestStandingAnswerUses(t *testing.T) {
	dir := usesFixture(t)
	var lines []lang.Line
	for n := 6; n <= 16; n++ {
		lines = append(lines, calcLine(n))
	}
	a := PHP{}.StandingCommand(lines)
	if err := runner.WriteFiles(dir, a.Files); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(a.Argv[0], a.Argv[1:]...)
	cmd.Dir = dir
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}

	got, err := PHP{}.ParseStanding(stdout)

	want := map[lang.Line]lang.Stand{
		calcLine(6):  {Lines: []lang.Line{calcLine(16), calcLine(26), {File: "src/Wide.php", Line: 8}}, Tests: []lang.Unit{}},
		calcLine(7):  {Lines: []lang.Line{calcLine(26)}, Tests: []lang.Unit{}},
		calcLine(8):  {Lines: []lang.Line{}, Tests: []lang.Unit{}},
		calcLine(9):  {Lines: []lang.Line{calcLine(21)}, Tests: []lang.Unit{}},
		calcLine(10): {Lines: []lang.Line{}, Tests: []lang.Unit{{Package: `Tests\Unit\CalcTest`, Test: "testSeed"}}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v (%v)\nwant %+v", got, err, want)
	}
}

// Through the runner on pcov's coverage map, a constant and a property
// default are covered by the tests running their uses, or naming them; a
// constant only untested code uses has none (unrun); one nothing uses is
// ignored (#856).
func TestStandingCoversDeclarations(t *testing.T) {
	dir := usesFixture(t)
	u := PHP{}.Units(0, nil)
	cmd := exec.Command(u.Argv[0], u.Argv[1:]...)
	cmd.Dir = dir
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	cov, err := PHP{}.ParseUnits(stdout)
	if err != nil {
		t.Fatal(err)
	}
	// The shadow copy leaves vendor out for the exec prefix to mount.
	c := runner.Config{Exec: runner.Exec{ExecPrefix: "ln -s /opt/todd-php/vendor vendor &&"}, TestTimeout: time.Minute}

	covering, ignored, err := covcache.CoveringTests(cov, []lang.Line{calcLine(6), calcLine(7), calcLine(8), calcLine(9), calcLine(10), calcLine(11)},
		runner.Standing(PHP{}, c, dir, nil))

	names := map[lang.Line][]string{}
	for l, units := range covering {
		names[l] = []string{}
		for _, u := range units {
			names[l] = append(names[l], u.Test)
		}
	}
	want := map[lang.Line][]string{calcLine(6): {"testAdds"}, calcLine(7): {}, calcLine(9): {"testShifted"}, calcLine(10): {"testSeed"}}
	if err != nil || !reflect.DeepEqual(names, want) || !reflect.DeepEqual(ignored, map[lang.Line]bool{calcLine(8): true}) {
		t.Errorf("covering %v, ignored %v (%v)\nwant %v, ignored line 8", names, ignored, err, want)
	}
}
