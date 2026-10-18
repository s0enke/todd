import { expect, test } from 'vitest';
import { next } from '../src/s12_type_exhaustive';
test('red', () => expect(next('red')).toBe('green'));
test('green', () => expect(next('green')).toBe('red'));
