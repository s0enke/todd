<?php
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
