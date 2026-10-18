import { expect, test } from 'vitest';
import { first } from '../src/s14_equivalent_rewritten';
test('one', () => expect(first([1])).toBe(1));
test('empty', () => expect(first([])).toBeUndefined());
