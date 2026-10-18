import { expect, test } from 'vitest';
import { add } from '../src/s1_fake_it';
test('2+2', () => expect(add(2, 2)).toBe(4));
