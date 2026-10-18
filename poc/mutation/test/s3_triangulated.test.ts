import { expect, test } from 'vitest';
import { add } from '../src/s3_triangulated';
test('2+2', () => expect(add(2, 2)).toBe(4));
test('2+3', () => expect(add(2, 3)).toBe(5));
