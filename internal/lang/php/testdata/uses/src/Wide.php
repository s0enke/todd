<?php
namespace Kata;

final class Wide extends Calc
{
    public function wider(Calc $c): int
    {
        return parent::LIMIT + $c->open;
    }
}
