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

    public function testSubFails(): void
    {
        $this->assertSame(1, Calc::sub(5, 3));
    }
}
