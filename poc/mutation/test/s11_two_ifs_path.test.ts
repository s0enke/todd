import { expect, test } from 'vitest';
import { score } from '../src/s11_two_ifs_path';
test('a only', () => expect(score(true, false)).toBe(1));
test('b only', () => expect(score(false, true)).toBe(2));
