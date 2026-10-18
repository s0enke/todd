import { expect, test } from 'vitest';
import { sum } from '../src/s9_loop_zero_one';
test('empty', () => expect(sum([])).toBe(0));
test('one', () => expect(sum([3])).toBe(3));
