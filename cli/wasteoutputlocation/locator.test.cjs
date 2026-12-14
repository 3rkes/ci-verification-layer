const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const test = require('node:test');

// Run folders and reference values form a closed set of synthetic names.
function openCurrent(root, run) {
  assert.ok(run === 'A' || run === 'B');
  const folder = path.join(root, run);
  try {
    const attempt = fs.readFileSync(path.join(folder, 'current'), 'utf8');
    if (attempt !== 'first' && attempt !== 'retry') return null;
    const read = name => fs.readFileSync(path.join(folder, attempt, name));
    return { report: read('report.txt'), evidence: read('evidence.txt') };
  } catch (error) {
    if (error.code === 'ENOENT') return null;
    throw error;
  }
}

const initial = {
  'A/current': 'first',
  'A/first/report.txt': 'published report A\n',
  'A/first/evidence.txt': 'published evidence A\n',
  'B/first/report.txt': 'interrupted report B\n',
  'keep.txt': 'unrelated output\n',
};

function write(root, name, bytes) {
  const filename = path.join(root, name);
  fs.mkdirSync(path.dirname(filename), { recursive: true });
  fs.writeFileSync(filename, bytes, { flag: 'wx' });
}

function fixture(t) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'waste-location-'));
  t.after(() => fs.rmSync(root, { recursive: true }));
  for (const [name, bytes] of Object.entries(initial)) {
    write(root, name, bytes);
    fs.utimesSync(path.join(root, name), 1, 1);
  }
  return root;
}

function assertOriginals(root) {
  for (const [name, bytes] of Object.entries(initial)) {
    const filename = path.join(root, name);
    assert.deepEqual(fs.readFileSync(filename), Buffer.from(bytes), name);
    assert.equal(fs.statSync(filename).mtimeMs, 1000, name);
  }
  assert.deepEqual(openCurrent(root, 'A'), {
    report: Buffer.from(initial['A/first/report.txt']),
    evidence: Buffer.from(initial['A/first/evidence.txt']),
  });
}

test('exact lookup of interrupted B returns no pair despite colliding A names', t => {
  const root = fixture(t);
  assert.equal(openCurrent(root, 'B'), null);
  // Even an explicit reference to the partial attempt cannot supply evidence.
  write(root, 'B/current', 'first');
  assert.equal(openCurrent(root, 'B'), null);
  assertOriginals(root);
});

test('successful B rerun selects only its new pair and preserves existing files', t => {
  const root = fixture(t);
  const reference = path.join(root, 'B/current');
  write(root, 'B/current', 'first');
  assert.equal(openCurrent(root, 'B'), null);
  write(root, 'B/retry/report.txt', 'completed report B\n');
  write(root, 'B/retry/evidence.txt', 'completed evidence B\n');
  assert.equal(openCurrent(root, 'B'), null);
  assert.equal(fs.readFileSync(reference, 'utf8'), 'first');
  fs.writeFileSync(reference, 'retry', { flag: 'r+' });
  assert.deepEqual(openCurrent(root, 'B'), {
    report: Buffer.from('completed report B\n'),
    evidence: Buffer.from('completed evidence B\n'),
  });
  assert.equal(fs.readFileSync(reference, 'utf8'), 'retry');
  assert.deepEqual(fs.readdirSync(path.join(root, 'B/first')), ['report.txt']);
  assertOriginals(root);
});
