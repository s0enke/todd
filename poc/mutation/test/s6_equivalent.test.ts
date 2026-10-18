import { expect, test } from 'vitest';
import { first } from '../src/s6_equivalent';
test('one', () => expect(first([1])).toBe(1));
test('empty', () => expect(first([])).toBeUndefined());
