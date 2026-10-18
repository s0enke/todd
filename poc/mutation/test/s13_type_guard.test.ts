import { expect, test } from 'vitest';
import { double } from '../src/s13_type_guard';
test('2', () => expect(double(2)).toBe(4));
test('3', () => expect(double(3)).toBe(6));
