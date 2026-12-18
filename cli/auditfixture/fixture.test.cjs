'use strict';

const assert = require('node:assert/strict');
const test = require('node:test');
const { dispatch } = require('./fixture.cjs');

test('explicitOnly', (t) => {
  const fixture = Object.freeze({ id: 'synthetic-1' });
  const fixtures = new Map([['sample', fixture]]);
  const calls = [];
  const consume = (value) => calls.push(value);
  const stdout = t.mock.method(process.stdout, 'write', () => true);
  const stderr = t.mock.method(process.stderr, 'write', () => true);

  assert.equal(dispatch(['--fixture', 'sample'], fixtures, consume), 0);
  assert.equal(calls.length, 1);
  assert.equal(calls[0], fixture);
  calls.length = 0;

  const invalid = [
    [],
    ['--fixture'],
    ['sample'],
    ['--fixture=sample'],
    ['--other', 'sample'],
    ['--fixture', 'sample', '--fixture', 'sample'],
    ['--fixture', '--fixture'],
    ['--fixture', 'sample', 'extra'],
    ['--fixture', ''],
    ['--fixture', 'unknown'],
    ['--fixture', 'https://example.invalid/sample'],
    ['--fixture', '/tmp/sample'],
    ['--fixture', './sample'],
    ['--fixture', '../sample'],
    ['--fixture', 'C:\\fixtures\\sample'],
    ['--fixture', ' sample'],
    ['--fixture', 'sample\n']
  ];

  // Even registry entries cannot turn a URL or path into an alias.
  fixtures.set('https://example.invalid/sample', fixture);
  fixtures.set('./sample', fixture);
  fixtures.set('sample\n', fixture);

  for (const argv of invalid) {
    assert.equal(dispatch(argv, fixtures, consume), 2);
    assert.equal(calls.length, 0);
  }

  assert.equal(stdout.mock.callCount(), 0);
  assert.equal(stderr.mock.callCount(), 0);
});
