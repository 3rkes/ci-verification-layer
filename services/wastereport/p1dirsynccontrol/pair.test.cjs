const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

function syncPath(filename) {
  const fd = fs.openSync(filename, 'r');
  try {
    fs.fsyncSync(fd);
  } finally {
    fs.closeSync(fd);
  }
}

// The accepted directory models the local consumer's view. Output is captured
// by the caller. The synthetic duration is a token, never a clock reading.
function finishPair(root, sync, emit) {
  for (const name of ['report.txt', 'report.json', '.']) {
    sync(path.join(root, 'staging', name));
  }
  fs.renameSync(path.join(root, 'staging'), path.join(root, 'accepted', 'next'));
  emit({ verdict: 'synthetic-pass', durationTicks: 7 });
}

function setup(t) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'p1-synthetic-'));
  t.after(() => fs.rmSync(root, { recursive: true, force: true }));
  fs.mkdirSync(path.join(root, 'accepted', 'prior'), { recursive: true });
  fs.mkdirSync(path.join(root, 'staging'));
  for (const [dir, value] of [['accepted/prior', 'old'], ['staging', 'new']]) {
    fs.writeFileSync(path.join(root, dir, 'report.txt'), value + '\n');
    fs.writeFileSync(path.join(root, dir, 'report.json'), JSON.stringify({ value }));
  }
  return root;
}

function checkPair(directory, text, json) {
  assert.deepEqual(fs.readdirSync(directory).sort(), ['report.json', 'report.txt']);
  assert.equal(fs.readFileSync(path.join(directory, 'report.txt'), 'utf8'), text);
  assert.equal(fs.readFileSync(path.join(directory, 'report.json'), 'utf8'), json);
}

test('synthetic: staging directory sync fails after both file syncs', t => {
  const root = setup(t);
  const completed = [];
  const output = [];
  const fault = new Error('synthetic directory sync failure');
  function sync(filename) {
    if (filename === path.join(root, 'staging')) throw fault;
    syncPath(filename);
    completed.push(path.relative(root, filename));
  }
  assert.throws(() => finishPair(root, sync, event => output.push(event)), e => e === fault);
  assert.deepEqual(completed, ['staging/report.txt', 'staging/report.json']);
  assert.deepEqual(output, []);
  assert.deepEqual(fs.readdirSync(path.join(root, 'accepted')), ['prior']);
  checkPair(path.join(root, 'accepted/prior'), 'old\n', '{"value":"old"}');
  checkPair(path.join(root, 'staging'), 'new\n', '{"value":"new"}');
});

test('synthetic: fully synced pair becomes accepted', t => {
  const root = setup(t);
  const completed = [];
  const output = [];
  finishPair(root, filename => {
    syncPath(filename);
    completed.push(path.relative(root, filename));
  }, event => output.push(event));
  assert.deepEqual(completed, ['staging/report.txt', 'staging/report.json', 'staging']);
  assert.deepEqual(fs.readdirSync(root), ['accepted']);
  assert.deepEqual(fs.readdirSync(path.join(root, 'accepted')).sort(), ['next', 'prior']);
  checkPair(path.join(root, 'accepted/next'), 'new\n', '{"value":"new"}');
  checkPair(path.join(root, 'accepted/prior'), 'old\n', '{"value":"old"}');
  assert.deepEqual(output, [{ verdict: 'synthetic-pass', durationTicks: 7 }]);
});
