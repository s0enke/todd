<?php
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
