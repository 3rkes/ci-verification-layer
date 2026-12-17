const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const jan = '2026-01-01T00:00:00.000Z';
const feb = '2026-02-01T00:00:00.000Z';
const mar = '2026-03-01T00:00:00.000Z';
const alpha = ['synthetic/alpha', jan, feb];
const beta = ['synthetic/beta', feb, mar];

function temp(t) {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'quickstart-'));
  t.after(() => fs.rmSync(tmp, { recursive: true, force: true }));
  return path.join(tmp, 'reports');
}

function invoke(root, args, options = []) {
  return spawnSync(process.execPath, [...options, 'render.cjs', root, ...args],
    { cwd: __dirname, encoding: 'utf8', env: {} });
}

function checkPair(dir, root, [repo, start, end], minutes) {
  assert.equal(path.dirname(dir), root);
  assert.deepEqual(fs.readdirSync(dir).sort(), ['report.json', 'report.txt']);
  const invocation = path.basename(dir);
  const json = fs.readFileSync(path.join(dir, 'report.json'), 'utf8');
  assert.deepEqual(JSON.parse(json), { invocation, repo, start, end, minutes });
  assert.equal(fs.readFileSync(path.join(dir, 'report.txt'), 'utf8'),
    ['Synthetic waste report', 'Invocation: ' + invocation, 'Repository: ' + repo,
      'UTC interval: [' + start + ', ' + end + ')', 'Subtotal: ' + minutes + ' minutes', ''].join('\n'));
}

function success(root, args, minutes) {
  const result = invoke(root, args);
  assert.equal(result.status, 0, result.stderr);
  const dir = result.stdout.trimEnd();
  assert.equal(result.stdout, dir + '\n');
  checkPair(dir, root, args, minutes);
  return dir;
}

test('absent root returns both readable artifacts for the selected interval', t => {
  const root = temp(t);
  success(root, alpha, 7);
  success(root, ['synthetic/alpha', jan, '2026-01-04T12:00:00.000Z'], 0);
});

test('reused root returns only the new pair despite identical subtotals', t => {
  const root = temp(t);
  const prior = success(root, alpha, 7);
  const current = success(root, beta, 7);
  assert.notEqual(current, prior);
  checkPair(prior, root, alpha, 7);
});

test('missing or invalid selection returns no pair with a prior run present', t => {
  const root = temp(t);
  const prior = success(root, alpha, 7);
  for (const args of [[], ['synthetic/other', jan, feb], [beta[0], feb, jan],
    [beta[0], '2026-02-01', mar]]) {
    const result = invoke(root, args);
    assert.equal(result.status, 1);
    assert.equal(result.stdout, '');
    assert.deepEqual(fs.readdirSync(root), [path.basename(prior)]);
  }
  checkPair(prior, root, alpha, 7);
});

test('second artifact write failure exposes no partial or stale pair', t => {
  const root = temp(t);
  const prior = success(root, alpha, 7);
  const fault = path.join(path.dirname(root), 'fault.cjs');
  fs.writeFileSync(fault, `
    const fs = require('node:fs');
    const write = fs.writeFileSync;
    fs.writeFileSync = (file, ...args) => {
      if (file.endsWith('/report.json')) throw new Error('synthetic second write failure');
      return write(file, ...args);
    };
  `);
  const result = invoke(root, beta, ['--require', fault]);
  assert.equal(result.status, 1);
  assert.match(result.stderr, /synthetic second write failure/);
  assert.equal(result.stdout, '');
  assert.deepEqual(fs.readdirSync(root), [path.basename(prior)]);
  checkPair(prior, root, alpha, 7);
});

for (const [selection, observed] of [
  [alpha, '2026-01-04T12:00:00.000Z'],
  [beta, '2026-02-04T12:00:00.000Z'],
]) {
  const [repo, start, end] = selection;
  test(`${repo} adjoining windows count the observation once across millisecond splits`, t => {
    const root = temp(t);
    const saved = new Map();

    function report(args, expected) {
      const dir = success(root, args, expected);
      for (const [file, bytes] of saved) {
        assert.deepEqual(fs.readFileSync(file), bytes, file);
      }
      const json = path.join(dir, 'report.json');
      const text = path.join(dir, 'report.txt');
      assert.ok(!saved.has(json), 'each invocation needs a new directory');
      saved.set(json, fs.readFileSync(json));
      saved.set(text, fs.readFileSync(text));
      return {
        json: JSON.parse(saved.get(json)).minutes,
        text: Number(/^Subtotal: (\d+) minutes$/m.exec(saved.get(text).toString())[1]),
      };
    }

    const whole = report(selection, 7);
    for (const [offset, before, after] of [[-1, 0, 7], [0, 0, 7], [1, 7, 0]]) {
      const split = new Date(Date.parse(observed) + offset).toISOString();
      const left = report([repo, start, split], before);
      const right = report([repo, split, end], after);
      assert.equal(left.json + right.json, whole.json, split);
      assert.equal(left.text + right.text, whole.text, split);
    }
  });
}
