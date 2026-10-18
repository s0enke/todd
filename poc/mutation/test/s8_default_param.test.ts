import { expect, test } from 'vitest';
import { greet } from '../src/s8_default_param';
test('bob', () => expect(greet('Bob')).toBe('Hello Bob'));
