<?php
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
