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
// each class's file.
func TestParseUnitsReadsTheTar(t *testing.T) {
	calc, other := `Tests\Unit\CalcTest`, `Tests\Unit\OtherTest`
	var lines, cases string
	var want []lang.Unit
	for i, u := range [][2]string{{calc, "testA"}, {calc, "testB"}, {calc, "testC"}, {calc, "testD"}, {calc, "testE"}, {calc, "testF"}, {other, "testA"}} {
		lines += fmt.Sprintf(`<line nr="%d"><covered by="%s:%s"/></line>`, i+1, u[0], u[1])
		cases += fmt.Sprintf(`<testcase name="%s" class="%s" file="/p/tests/Unit/%s.php" time="0.5"/>`, u[1], u[0], strings.TrimPrefix(u[0], `Tests\Unit\`))
		want = append(want, lang.Unit{Package: u[0], Test: u[1], Ran: []lang.Block{{File: "src/Calc.php", From: i + 1, To: i + 1}}, Elapsed: 500 * time.Millisecond})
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

	packages := map[string]string{calc: "tests/Unit/CalcTest.php", other: "tests/Unit/OtherTest.php"}
	if err != nil || !reflect.DeepEqual(m.Units, want) || !reflect.DeepEqual(m.Packages, packages) {
		t.Errorf("got %+v, %v, %v\nwant %+v, %v", m.Units, m.Packages, err, want, packages)
	}
}
