import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { chmod, link, mkdir, mkdtemp, open, rename, rm, unlink, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';

const roles = ['text', 'json'];
const limit = 1024 * 1024;
const reports = { text: 'Observed 12 s\n', json: '{"observed":12}\n' };
const digest = bytes => createHash('sha256').update(bytes).digest('hex');

async function withFile(path, flags, use) {
  const file = await open(path, flags, 0o600);
  try {
    return await use(file);
  } finally {
    await file.close();
  }
}

function identity({ dev, ino }) {
  if (typeof dev !== 'bigint' || dev < 0n || typeof ino !== 'bigint' || ino <= 0n) {
    throw new Error('identity unavailable');
  }
  return { dev, ino };
}

async function descriptor(file) {
  const stat = await file.stat({ bigint: true });
  assert.ok(stat.isFile());
  return identity(stat);
}

// Keep the original reader alive even when its directory entry is replaced.
async function fixture(t, invocation, padded = false) {
  const root = await mkdtemp(join(tmpdir(), 'report-freshness-'));
  const pins = [];
  t.after(async () => {
    try {
      await Promise.all(pins.map(pin => pin.close()));
    } finally {
      await rm(root, { recursive: true });
    }
  });
  const dir = join(root, invocation);
  await mkdir(dir, { mode: 0o700 });
  const files = {};
  for (const role of roles) {
    const path = join(dir, role);
    const bytes = Buffer.from(padded ? reports[role].padEnd(limit) : reports[role]);
    files[role] = await withFile(path, 'wx', async writer => {
      const original = await descriptor(writer);
      const pin = await open(path, 'r');
      pins.push(pin);
      assert.deepEqual(await descriptor(pin), original);
      await writer.writeFile(bytes);
      await writer.chmod(0o400);
      await writer.sync();
      return { path, pin, original, bytes };
    });
  }
  assert.notDeepEqual(files.text.original, files.json.original);
  for (const directory of [dir, root]) {
    await withFile(directory, 'r', file => file.sync());
  }
  // Issue only after both writers have closed and directory syncs succeeded.
  for (const role of roles) {
    const { original, bytes } = files[role];
    files[role].receipt = Object.freeze({
      invocation, role, ...original, length: bytes.length, sha256: digest(bytes),
    });
  }
  return { invocation, files };
}

async function boundedRead(file) {
  const bytes = Buffer.alloc(limit);
  let offset = 0;
  while (offset < limit) {
    const { bytesRead } = await file.read(bytes, offset, limit - offset, offset);
    if (!bytesRead) return bytes.subarray(0, offset);
    offset += bytesRead;
  }
  const probe = await file.read(Buffer.alloc(1), 0, 1, offset);
  if (probe.bytesRead) throw new Error('overflow');
  return bytes;
}

function requireIdentity(actual, expected, source) {
  if (actual.dev !== expected.dev || actual.ino !== expected.ino) {
    throw new Error('reopened descriptor differs from ' + source);
  }
}

async function verifyRole(invocation, role, { path, pin, receipt }) {
  if (!receipt) throw new Error('missing receipt');
  if (!invocation || receipt.invocation !== invocation) throw new Error('wrong invocation');
  if (receipt.role !== role) throw new Error('wrong role');
  await withFile(path, 'r', async file => {
    const actual = await descriptor(file);
    requireIdentity(actual, await descriptor(pin), 'pin');
    requireIdentity(actual, identity(receipt), 'receipt');
    const bytes = await boundedRead(file);
    if (bytes.length !== receipt.length) throw new Error('length mismatch');
    if (digest(bytes) !== receipt.sha256) throw new Error('digest mismatch');
  });
}

async function verify({ invocation, files }) {
  for (const role of roles) await verifyRole(invocation, role, files[role]);
}

for (const [current, stale] of [['A', 'B'], ['B', 'A']]) {
  test('intact run ' + current + ' and independent freshness controls', async t => {
    const run = await fixture(t, current);
    const old = await fixture(t, stale);
    await verify(run);
    await verify(old);
    for (const role of roles) {
      const file = run.files[role];
      const previous = old.files[role];
      const peer = roles.find(other => other !== role);
      assert.notDeepEqual(file.original, previous.original);
      await t.test(current + ' ' + role + ' rejects old receipt with current object', async () => {
        const files = { ...run.files, [role]: { ...file, receipt: previous.receipt } };
        await verifyRole(current, peer, files[peer]);
        await assert.rejects(verify({ ...run, files }), /^Error: wrong invocation$/);
      });
      await t.test(current + ' ' + role + ' rejects current receipt with old byte-identical object', async () => {
        const saved = file.path + '.saved';
        await rename(file.path, saved);
        try {
          await link(previous.path, file.path);
          await withFile(file.path, 'r', async candidate => {
            assert.deepEqual(await descriptor(candidate), previous.original);
            const bytes = await boundedRead(candidate);
            assert.deepEqual(bytes, file.bytes);
            assert.equal(digest(bytes), file.receipt.sha256);
          });
          await verifyRole(current, peer, run.files[peer]);
          await assert.rejects(verify(run), { message: 'reopened descriptor differs from pin' });
        } finally {
          await rename(saved, file.path);
        }
        await verify(run);
      });
    }
  });
}

for (const role of roles) {
  test(role + ' requires complete independent evidence and a live pin', async t => {
    const run = await fixture(t, 'A');
    const file = run.files[role];
    const peer = roles.find(other => other !== role);
    await verify(run);
    for (const [change, reason] of [
      [null, 'missing receipt'],
      [{ invocation: undefined }, 'wrong invocation'],
      [{ role: undefined }, 'wrong role'],
      [{ role: peer }, 'wrong role'],
      [{ dev: undefined }, 'identity unavailable'],
      [{ ino: 0n }, 'identity unavailable'],
      [{ ino: file.original.ino + 1n }, 'reopened descriptor differs from receipt'],
      [{ dev: file.original.dev + 1n }, 'reopened descriptor differs from receipt'],
    ]) {
      const receipt = change && { ...file.receipt, ...change };
      const files = { ...run.files, [role]: { ...file, receipt } };
      await assert.rejects(verify({ ...run, files }), { message: reason });
    }
    await assert.rejects(verifyRole('B', role, file), /wrong invocation/);
    await file.pin.close();
    await assert.rejects(verify(run), { code: 'EBADF' });
  });

  test(role + ' rejects truncation, same-length corruption and missing file', async t => {
    const run = await fixture(t, 'A');
    const { path, bytes } = run.files[role];
    await verify(run);
    // Deliberate fault injection on the same inode.
    await chmod(path, 0o600);
    await writeFile(path, bytes.subarray(1));
    await assert.rejects(verify(run), /length mismatch/);
    await writeFile(path, Buffer.alloc(bytes.length, 32));
    await assert.rejects(verify(run), /digest mismatch/);
    await unlink(path);
    await assert.rejects(verify(run), { code: 'ENOENT' });
  });

  test(role + ' accepts independent 1 MiB at EOF and rejects one extra space', async t => {
    const run = await fixture(t, 'A', true);
    await verify(run);
    const { path } = run.files[role];
    await chmod(path, 0o600);
    await writeFile(path, ' ', { flag: 'a' });
    await assert.rejects(verify(run), /overflow/);
  });
}

test('short reads must reach the one-byte probe and propagate its I/O error', async () => {
  let position = 0;
  const fault = new Error('probe read failed');
  const reader = {
    async read(buffer, offset, length, start) {
      assert.equal(start, position);
      if (start === limit) {
        assert.equal(length, 1);
        throw fault;
      }
      const bytesRead = Math.min(length, 4096);
      position += bytesRead;
      return { bytesRead };
    },
  };
  await assert.rejects(boundedRead(reader), error => error === fault);
});
