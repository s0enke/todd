package php

import (
	"archive/tar"
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// The commands that run only some tests filter Codeception's run by
// "Class:method": a unit by its method or its whole class, a name in any
// class, nothing for no unit. Units with no list runs the whole suite.
func TestCommandsFilterTheirTests(t *testing.T) {
	p := PHP{Suites: "unit"}
	adds, other := lang.Unit{Package: `Tests\Unit\CalcTest`, Test: "testAdds"}, lang.Unit{Package: `Tests\Unit\OtherTest`}
	for _, c := range []struct {
		name string
		argv []string
		want string
	}{
		{"units", p.UnitsCommand(nil, []lang.Unit{adds, other}), `unit:/\A(?:Tests\\Unit\\CalcTest:testAdds(?: |$)|Tests\\Unit\\OtherTest:)/`},
		{"no units", p.UnitsCommand(nil, []lang.Unit{}), `unit:/(?!)/`},
		{"names", p.NamedTestsCommand(0, []string{"testAdds", "testZero"}), `unit:/:(?:testAdds|testZero)(?: |$)/`},
		{"units with coverage", p.Units(0, []lang.Unit{other}).Argv, `unit:/\A(?:Tests\\Unit\\OtherTest:)/`},
		{"all with coverage", p.Units(0, nil).Argv, "unit"},
	} {
		if got := c.argv[len(c.argv)-1]; got != c.want {
			t.Errorf("%s: filter %q, want %q", c.name, got, c.want)
		}
	}
}

// ParseUnits reads Units' tar: each unit, sorted by class and method, with
// the lines it ran by path from the project root and how long it ran, and
// each class's file. The report lists them out of order, neither sorted
// nor reversed in any rotation, as a small map may hand them on.
func TestParseUnitsReadsTheTar(t *testing.T) {
	calc, other := `Tests\Unit\CalcTest`, `Tests\Unit\OtherTest`
	var lines, cases string
	for i, u := range []lang.UnitID{{calc, "testC"}, {calc, "testA"}, {other, "testA"}, {calc, "testF"}, {calc, "testB"}, {calc, "testE"}, {calc, "testD"}} {
		lines += fmt.Sprintf(`<line nr="%d"><covered by="%s:%s"/></line>`, i+1, u[0], u[1])
		cases += fmt.Sprintf(`<testcase name="%s" class="%s" file="/p/tests/Unit/%s.php" time="0.5"/>`, u[1], u[0], strings.TrimPrefix(u[0], `Tests\Unit\`))
	}
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	for name, content := range map[string]string{
		"root":             "/p\n",
		"cov/index.xml":    `<phpunit><project source="/p/src"/></phpunit>`,
		"cov/Calc.php.xml": `<phpunit><file name="Calc.php" path="/"><coverage>` + lines + `</coverage></file></phpunit>`,
		"junit.xml":        `<testsuites><testsuite>` + cases + `</testsuite></testsuites>`,
	} {
		if err := w.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(content))}); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	m, err := PHP{}.ParseUnits(b.Bytes())

	unit := func(class, test string, line int) lang.Unit {
		return lang.Unit{Package: class, Test: test, Ran: []lang.Block{{File: "src/Calc.php", From: line, To: line}}, Elapsed: 500 * time.Millisecond}
	}
	want := []lang.Unit{unit(calc, "testA", 2), unit(calc, "testB", 5), unit(calc, "testC", 1), unit(calc, "testD", 7), unit(calc, "testE", 6), unit(calc, "testF", 4), unit(other, "testA", 3)}
	packages := map[string]string{calc: "tests/Unit/CalcTest.php", other: "tests/Unit/OtherTest.php"}
	if err != nil || !reflect.DeepEqual(m.Units, want) || !reflect.DeepEqual(m.Packages, packages) {
		t.Errorf("got %+v, %v, %v\nwant %+v, %v", m.Units, m.Packages, err, want, packages)
	}
}
