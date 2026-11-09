<?php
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
