//go:build php

package php

import (
	"bytes"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/parsing"
)

// shaper parses through real PHP (nikic/php-parser from Codeception's
// vendor), as todd runs it: the php compose service (make corpus-php).
func shaper(t *testing.T) lang.Language {
	dir := t.TempDir()
	if err := os.Symlink("/opt/todd-php/vendor", dir+"/vendor"); err != nil {
		t.Fatal(err)
	}
	return parsing.Wrap(func() PHP {
		out := git.Ignored(dir)
		return NewOf(out)
	}(), dir, func(stdin []byte, argv []string) ([]byte, error) {
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Dir, cmd.Stdin = dir, bytes.NewReader(stdin)
		return cmd.Output()
	})
}

const calc = `<?php
namespace Kata;

use Foo\Bar;

final class Calc
{
    public static function add(int $a, int $b): int
    {
        return $a + $b;
    }
}

function helper(): int { return 1; }
`

// A method or function's key, lines and whether it may run with no call
// that names it (a method: through an interface, a parent, magic).
func TestShapeFuncs(t *testing.T) {
	s, err := shaper(t).Shape([]byte(calc))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]lang.Func{
		`Kata\Calc::add`: {From: 8, To: 11, Implicit: true},
		`Kata\helper`:    {From: 14, To: 14},
	}
	if len(s.Funcs) != len(want) {
		t.Errorf("funcs %v, want %v", s.Funcs, want)
	}
	for k, w := range want {
		f := s.Funcs[k]
		if f.From != w.From || f.To != w.To || f.Implicit != w.Implicit || f.Body == "" {
			t.Errorf("%s: got %+v, want lines %d-%d, implicit %v, a body hash", k, f, w.From, w.To, w.Implicit)
		}
	}
}

// The classes a file declares and those it names, by full name (#286): a
// test that only reads a constant names the constant's class.
func TestShapeClassesAndNames(t *testing.T) {
	s, err := shaper(t).Shape([]byte(`<?php
namespace Tests\Unit;

use Kata\Consts;

final class ConstsTest extends \Codeception\Test\Unit
{
    public function testMax(): void
    {
        $this->assertSame(5, Consts::MAX);
    }
}
`))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{`Tests\Unit\ConstsTest`}; !slices.Equal(s.Classes, want) {
		t.Errorf("classes %v, want %v", s.Classes, want)
	}
	if want := []string{`Codeception\Test\Unit`, `Kata\Consts`}; !slices.Equal(s.Names, want) {
		t.Errorf("names %v, want %v", s.Names, want)
	}
}

// The hashes ignore formatting and comments; each part changes only with
// its own code: a body, the use statements, the rest (no methods).
func TestShapeHashes(t *testing.T) {
	l := shaper(t)
	shape := func(src string) lang.Shape {
		s, err := l.Shape([]byte(src))
		if err != nil {
			t.Fatalf("%v\n%s", err, src)
		}
		return s
	}
	base := shape(calc)
	add, helper := base.Funcs[`Kata\Calc::add`].Body, base.Funcs[`Kata\helper`].Body
	for _, c := range []struct {
		name                    string
		src                     string
		skeleton, imports, adds bool // changed?
	}{
		{"reformatted", "<?php\nnamespace Kata;\nuse Foo\\Bar;\n// a comment\nfinal class Calc {\n    # hash\n    public static function add(int $a, int $b): int { /* block */ return $a+$b; } // trailing\n}\nfunction helper(): int\n{\n    return 1;\n}\n", false, false, false},
		{"body", strings.Replace(calc, "$a + $b", "$a - $b", 1), false, false, true},
		{"use", strings.Replace(calc, "use Foo\\Bar;", "use Foo\\Bar;\nuse Foo\\Baz;", 1), false, true, false},
		{"property", strings.Replace(calc, "{\n    public static", "{\n    private int $n = 0;\n\n    public static", 1), true, false, false},
		{"new method", strings.Replace(calc, "    }\n}\n", "    }\n\n    public function sub(): int { return 0; }\n}\n", 1), false, false, false},
	} {
		s := shape(c.src)
		if (s.Skeleton != base.Skeleton) != c.skeleton || (s.Imports != base.Imports) != c.imports ||
			(s.Funcs[`Kata\Calc::add`].Body != add) != c.adds || s.Funcs[`Kata\helper`].Body != helper {
			t.Errorf("%s: skeleton, imports, add changed: %v %v %v, want %v %v %v",
				c.name, s.Skeleton != base.Skeleton, s.Imports != base.Imports, s.Funcs[`Kata\Calc::add`].Body != add,
				c.skeleton, c.imports, c.adds)
		}
	}
}

// A docblock on a declaration is code: reflection reads it, and PHPUnit,
// Codeception and their extensions act on its tags (Q85). Every other
// comment, and a docblock on no declaration, leaves the shape alone.
func TestShapeDocblocks(t *testing.T) {
	l := shaper(t)
	shape := func(src string) lang.Shape {
		s, err := l.Shape([]byte(src))
		if err != nil {
			t.Fatalf("%v\n%s", err, src)
		}
		return s
	}
	same := func(a, b lang.Shape) bool {
		if a.Skeleton != b.Skeleton || a.Imports != b.Imports || len(a.Funcs) != len(b.Funcs) {
			return false
		}
		for k, f := range a.Funcs {
			if b.Funcs[k].Body != f.Body {
				return false
			}
		}
		return true
	}
	const src = "<?php\nnamespace Kata;\n\nfinal class Calc\n{\n    const ONE = 1;\n    public int $n = 0;\n\n    public function __construct(private int $x = 0, private int $y = 0) {}\n\n    public function add(int $a, int $b): int\n    {\n        return $a + $b;\n    }\n}\n\nenum Suit\n{\n    case Hearts;\n}\n\nfunction helper(): int { return 1; }\n"
	base := shape(src)
	for _, c := range []struct {
		name, old, new string
		code           bool
	}{
		{"class", "final class Calc", "/** @group a */\nfinal class Calc", true},
		{"constant", "    const ONE", "    /** @var int */\n    const ONE", true},
		{"property", "    public int $n", "    /** @var int */\n    public int $n", true},
		{"promoted property", "(private int $x", "(/** @var int */ private int $x", true}, // reflection reads it as a property's
		{"method", "    public function add", "    /** @dataProvider rows */\n    public function add", true},
		{"enum case", "    case Hearts", "    /** @deprecated */\n    case Hearts", true},
		{"function", "function helper", "/** @test */\nfunction helper", true},
		{"line comment", "        return $a", "        // the sum\n        return $a", false},
		{"hash comment", "        return $a", "        # the sum\n        return $a", false},
		{"block comment", "        return $a", "        /* the sum */\n        return $a", false},
		{"docblock on no declaration", "        return $a", "        /** @var int $a */\n        return $a", false},
	} {
		if !strings.Contains(src, c.old) {
			t.Fatalf("%s: %q not in source", c.name, c.old)
		}
		if changed := !same(base, shape(strings.Replace(src, c.old, c.new, 1))); changed != c.code {
			t.Errorf("%s: shape changed %v, want %v", c.name, changed, c.code)
		}
	}
	// A promoted property's docblock is its own, not just its method's.
	onX := strings.Replace(src, "(private int $x", "(/** @var int */ private int $x", 1)
	onY := strings.Replace(src, ", private int $y", ", /** @var int */ private int $y", 1)
	if same(shape(onX), shape(onY)) {
		t.Error("a docblock moved to another promoted property, shape unchanged")
	}
}

const calcTest = `<?php
namespace Tests\Unit;

use Kata\Calc;

final class CalcTest extends \Codeception\Test\Unit
{
    protected function _before(): void {}

    public function testAdds(): void
    {
        $this->assertSame(5, Calc::add(2, 3));
    }

    public function testZero(): void { $this->assertSame(0, Calc::add(0, 0)); }

    private function helper(): int { return 1; }
}
`

// A test is a public method named test*, by its name: the name
// NamedTestsCommand runs. Tests and NonTests (the file without its tests)
// ignore formatting and comments; each changes only with its own code.
func TestTestsAndNonTests(t *testing.T) {
	l := shaper(t)
	parse := func(src string) (map[string]string, string) {
		tests, err1 := l.Tests([]byte(src))
		nonTests, err2 := l.NonTests([]byte(src))
		if err1 != nil || err2 != nil {
			t.Fatalf("%v %v\n%s", err1, err2, src)
		}
		return tests, nonTests
	}
	tests, nonTests := parse(calcTest)
	if len(tests) != 2 || tests["testAdds"] == "" || tests["testZero"] == "" || nonTests == "" {
		t.Fatalf("tests %v, non-tests %q: want testAdds, testZero and the rest", tests, nonTests)
	}
	for _, c := range []struct {
		name           string
		src            string
		adds, nonTests bool // changed?
	}{
		{"reformatted", strings.Replace(calcTest, "    public function testAdds(): void\n    {\n", "    // adds\n    public function testAdds(): void {\n", 1), false, false},
		{"test", strings.Replace(calcTest, "Calc::add(2, 3)", "Calc::add(3, 2)", 1), true, false},
		{"docblock", strings.Replace(calcTest, "    public function testAdds", "    /** @dataProvider rows */\n    public function testAdds", 1), true, false}, // Q85
		{"helper", strings.Replace(calcTest, "return 1;", "return 2;", 1), false, true},
		{"use", strings.Replace(calcTest, "use Kata\\Calc;", "use Kata\\Calc;\nuse Kata\\Sub;", 1), false, true},
	} {
		got, rest := parse(c.src)
		if (got["testAdds"] != tests["testAdds"]) != c.adds || got["testZero"] != tests["testZero"] || (rest != nonTests) != c.nonTests {
			t.Errorf("%s: testAdds, non-tests changed: %v %v, want %v %v", c.name, got["testAdds"] != tests["testAdds"], rest != nonTests, c.adds, c.nonTests)
		}
	}
}

// Each line of a statement maps to the line it starts on, where coverage
// counts it. A statement with inner statements owns only its header; a
// declaration, a property, braces, else and comments own no line.
func TestStatementLines(t *testing.T) {
	src := `<?php
declare(strict_types=1);

namespace Kata;

use Foo\Bar;
use Foo\{Baz, Qux};

function helper(): int
{
    return 1;
}

abstract class Calc
{
    private int $n = 0;

    abstract public function base(): int;

    public function sum(array $xs): int
    {
        $total = 0;
        foreach ($xs as $x) {
            if ($x > 0
                && $x < 100) {
                $total += $x;
            } else {
                // skip
                continue;
            }
        }
        return $this->clamp(
            $total
        );
    }
}
`
	got, err := shaper(t).StatementLines([]byte(src))
	want := map[int]int{11: 11, 22: 22, 23: 23, 24: 24, 25: 24, 26: 26, 29: 29, 32: 32, 33: 32, 34: 32}
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
}

// A source PHP cannot parse is an error.
func TestShapeUnparsable(t *testing.T) {
	if _, err := shaper(t).Shape([]byte("<?php\nclass {\n")); err == nil {
		t.Error("got no error")
	}
}
