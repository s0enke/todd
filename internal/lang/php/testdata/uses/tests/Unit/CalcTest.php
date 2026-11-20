<?php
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
