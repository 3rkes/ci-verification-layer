import assert from 'node:assert/strict';
import test from 'node:test';
import { cases } from './expectations.mjs';
import { evaluate } from './witness.mjs';

for (const [name, envelope, expected] of cases) {
  test(name, () => {
    assert.deepStrictEqual(evaluate(envelope), expected);
  });
}
