//go:build php

// Package contract holds the PHP adapter's tests with real Codeception
// and Infection, in the php compose service (make corpus-php). They live
// outside php so that php's mutants meet only its fast unit tests first,
// and the real tools only for the mutants those miss (Q100), as
// golang/contract's.
package contract

import (
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// codeception is a Codeception project of one unit suite, its config and
// actor, with files.
func codeception(files map[string]string) map[string]string {
	p := map[string]string{
		"codeception.yml":              "namespace: Tests\nsupport_namespace: Support\npaths:\n  tests: tests\n  output: tests/_output\n  data: tests/Support/Data\n  support: tests/Support\n  envs: tests/_envs\nactor_suffix: Tester\n",
		"tests/Unit.suite.yml":         "actor: UnitTester\nmodules:\n  enabled: [Asserts]\n",
		"tests/Support/UnitTester.php": "<?php\nnamespace Tests\\Support;\n\nclass UnitTester extends \\Codeception\\Actor\n{\n    use _generated\\UnitTesterActions;\n}\n",
	}
	maps.Copy(p, files)
	return p
}

// vendored is the Codeception project of files, committed, with the
// image's vendor/ linked in.
func vendored(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := fixture.Committed(t, codeception(files))
	if err := os.Symlink("/opt/todd-php/vendor", filepath.Join(dir, "vendor")); err != nil {
		t.Fatal(err)
	}
	return dir
}

// coverageCalc is Calc with add, sub and mul at the lines add, sub and mul
// name.
const coverageCalc = `<?php
namespace Kata;

final class Calc
{
    public static function add(int $a, int $b): int
    {
        return $a + $b;
    }

    public static function sub(int $a, int $b): int
    {
        if ($a < 0) {
            return 0;
        }
        return $a - $b;
    }

    public static function mul(int $a, int $b): int
    {
        return $a * $b;
    }
}
`

// subFails is coverage's failing test, the only one that runs sub.
const subFails = `    public function testSubFails(): void
    {
        $this->assertSame(1, Calc::sub(5, 3));
    }

`

// coverage is coverageCalc with tests of add, sub (failing) and mul, mul's
// through a data provider; green leaves out the failing test, so no test
// runs sub.
func coverage(green bool) map[string]string {
	test := `<?php
namespace Tests\Unit;

require_once __DIR__ . '/../../src/Calc.php';

use Kata\Calc;

final class CalcTest extends \Codeception\Test\Unit
{
    public function testAdds(): void
    {
        $this->assertSame(5, Calc::add(2, 3));
    }

` + subFails + `    #[\Codeception\Attribute\DataProvider('products')]
    public function testMultiplies(int $a, int $b, int $product): void
    {
        $this->assertSame($product, Calc::mul($a, $b));
    }

    public static function products(): array
    {
        return ['small' => [2, 3, 6], 'zero' => [0, 7, 0]];
    }
}
`
	if green {
		test = strings.Replace(test, subFails, "", 1)
	}
	return map[string]string{"src/Calc.php": coverageCalc, "tests/Unit/CalcTest.php": test}
}

// Calc's methods in coverageCalc, by line.
func add(l int) bool { return l >= 6 && l <= 9 }
func sub(l int) bool { return l >= 11 && l <= 17 }
func mul(l int) bool { return l >= 19 && l <= 22 }

// providers has a data provider used by two tests, through Codeception's
// attribute and the @dataProvider docblock; it calls Calc::pairs (line 18).
var providers = map[string]string{
	"src/Calc.php": `<?php
namespace Kata;

final class Calc
{
    public static function add(int $a, int $b): int
    {
        return $a + $b;
    }

    public static function mul(int $a, int $b): int
    {
        return $a * $b;
    }

    public static function pairs(): array
    {
        return [[2, 3], [0, 7]];
    }
}
`,
	"tests/Unit/CalcTest.php": `<?php
namespace Tests\Unit;

require_once __DIR__ . '/../../src/Calc.php';

use Kata\Calc;

final class CalcTest extends \Codeception\Test\Unit
{
    public function testAdds(): void
    {
        $this->assertSame(5, Calc::add(2, 3));
    }

    #[\Codeception\Attribute\DataProvider('products')]
    public function testMultiplies(int $a, int $b, int $product): void
    {
        $this->assertSame($product, Calc::mul($a, $b));
    }

    /** @dataProvider products */
    public function testMultipliesSwapped(int $a, int $b, int $product): void
    {
        $this->assertSame($product, Calc::mul($b, $a));
    }

    public static function products(): array
    {
        $p = Calc::pairs();
        return ['small' => [$p[0][0], $p[0][1], 6], 'zero' => [$p[1][0], $p[1][1], 0]];
    }
}
`,
}

// uses has class constants and property defaults used in the ways
// TestStandingAnswerUses names.
var uses = map[string]string{
	"src/Calc.php": `<?php
namespace Kata;

class Calc
{
    public const LIMIT = 10;
    const TWICE = self::LIMIT * 2;
    const UNUSED = 1;
    private int $offset = 3;
    public static array $seed = [1];
    public int $open = 0;
    const NAMED = 'n';

    public static function add(int $a, int $b): int
    {
        return min($a + $b, self::LIMIT);
    }

    public function shifted(int $a): int
    {
        return $a + $this->offset;
    }

    public static function twice(): int
    {
        return static::TWICE;
    }
}
`,
	"src/Wide.php": `<?php
namespace Kata;

final class Wide extends Calc
{
    public function wider(Calc $c): int
    {
        return parent::LIMIT + $c->open;
    }
}
`,
	"tests/Unit/CalcTest.php": `<?php
namespace Tests\Unit;

require_once __DIR__ . '/../../src/Calc.php';

use Kata\Calc;

final class CalcTest extends \Codeception\Test\Unit
{
    private string $named = '';

    protected function _before(): void
    {
        $this->named = Calc::NAMED;
    }

    public function testAdds(): void
    {
        $this->assertSame(5, Calc::add(2, 3));
    }

    public function testShifted(): void
    {
        $this->assertSame(5, (new Calc())->shifted(2));
    }

    public function testSeed(): void
    {
        $this->assertSame([1], Calc::$seed);
    }
}
`,
}

// autoload has Calc loaded by its own vendor/autoload.php, lazily on
// first use, as a project's Composer autoloader would: no test requires
// it.
var autoload = map[string]string{
	"src/Calc.php": `<?php
namespace Kata;

fwrite(STDERR, "Calc loaded\n");

final class Calc
{
    const THREE = 3;
    public static array $seed = [1, 2];

    public static function mul(int $a, int $b): int
    {
        return $a * $b;
    }

    public static function pairs(): array
    {
        return [[2, self::THREE], [0, 7]];
    }
}
`,
	"tests/Unit/CalcTest.php": `<?php
namespace Tests\Unit;

use Kata\Calc;

final class CalcTest extends \Codeception\Test\Unit
{
    #[\Codeception\Attribute\DataProvider('products')]
    public function testMultiplies(int $a, int $b, int $product): void
    {
        $this->assertSame($product, Calc::mul($a, $b));
    }

    public static function products(): array
    {
        $p = Calc::pairs();
        return ['small' => [$p[0][0], $p[0][1], 6], 'zero' => [$p[1][0], $p[1][1], 0]];
    }
}
`,
	"vendor/autoload.php": `<?php
// The image's Composer autoloader with the fixture's PSR-4 entry, as a
// project's own vendor/ would load src/: lazily, on first use.
$loader = require '/opt/todd-php/vendor/autoload.php';
$loader->addPsr4('Kata\\', __DIR__ . '/../src/');
return $loader;
`,
}

// units has two test classes that share a method name, and a name that
// another one starts with (testAdds, testAddsMore).
var units = map[string]string{
	"tests/Unit/CalcTest.php": `<?php
namespace Tests\Unit;

final class CalcTest extends \Codeception\Test\Unit
{
    public function testAdds(): void
    {
        $this->assertTrue(true);
    }

    public function testAddsMore(): void
    {
        $this->assertTrue(true);
    }
}
`,
	"tests/Unit/OtherTest.php": `<?php
namespace Tests\Unit;

final class OtherTest extends \Codeception\Test\Unit
{
    public function testAdds(): void
    {
        $this->assertTrue(true);
    }

    public function testZero(): void
    {
        $this->assertTrue(true);
    }
}
`,
}

// logEntry is one mutant of Infection's JSON log.
type logEntry struct {
	Mutator struct{ OriginalStartLine int }
}

// mutationReport runs a mutation command in dir and gives its report: the
// file report, or its stdout if report is "" (Q149).
func mutationReport(t *testing.T, dir string, argv []string, report string) []byte {
	t.Helper()
	var stderr strings.Builder
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir, cmd.Stderr = dir, &stderr
	b, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v: %s%s", err, b, stderr.String())
	}
	if report != "" {
		if b, err = os.ReadFile(filepath.Join(dir, report)); err != nil {
			t.Fatal(err)
		}
	}
	return b
}

// mutationLines runs a mutation command in dir and reads its report: the
// lines of the mutants run and of those listed uncovered.
func mutationLines(t *testing.T, dir string, argv []string, report string) (run, uncovered []int) {
	t.Helper()
	var r struct{ Log map[string]json.RawMessage }
	if err := json.Unmarshal(mutationReport(t, dir, argv, report), &r); err != nil {
		t.Fatal(err)
	}
	for status, raw := range r.Log {
		var entries []logEntry
		_ = json.Unmarshal(raw, &entries) // stats: no mutants
		for _, e := range entries {
			if status == "uncovered" {
				uncovered = append(uncovered, e.Mutator.OriginalStartLine)
			} else {
				run = append(run, e.Mutator.OriginalStartLine)
			}
		}
	}
	return run, uncovered
}
