import { expect, test } from 'vitest';
import { sum } from '../src/s10_loop_many';
test('empty', () => expect(sum([])).toBe(0));
test('one', () => expect(sum([3])).toBe(3));
test('many', () => expect(sum([1, 2])).toBe(3));
