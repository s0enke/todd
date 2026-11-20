<?php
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
