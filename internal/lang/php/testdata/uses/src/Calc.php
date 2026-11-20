<?php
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
