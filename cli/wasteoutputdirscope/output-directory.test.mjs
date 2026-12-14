import assert from 'node:assert/strict';
import { mkdir, mkdtemp, readFile, realpath, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';

const filenames = ['report.json', 'report.md'];

async function fixture(t) {
  const root = await mkdtemp(join(tmpdir(), 'waste-output-'));
  t.after(() => rm(root, { recursive: true, force: true }));
  const selected = join(await realpath(root), 'selected');
  const sibling = join(await realpath(root), 'sibling');
  await Promise.all([mkdir(selected), mkdir(sibling)]);
  return {
    request: Object.freeze({ directory: selected, scope: 'fixture', invocation: 'run-1' }),
    sibling,
  };
}

async function render(directory, { scope, invocation }, count) {
  const documents = [
    JSON.stringify({ scope, invocation, count }),
    `# Synthetic report\nScope: ${scope}\nInvocation: ${invocation}\nCount: ${count}\n`,
  ];
  for (const [index, filename] of filenames.entries()) {
    await writeFile(join(directory, filename), documents[index], { flag: 'wx' });
  }
  return directory;
}

async function accept(request, renderedDirectory, read = readFile) {
  if (renderedDirectory !== request.directory) throw new Error('Unexpected output directory');
  try {
    const json = await read(join(request.directory, 'report.json'), 'utf8');
    const markdown = await read(join(request.directory, 'report.md'), 'utf8');
    const { scope, invocation, count } = JSON.parse(json);
    if (scope === request.scope && invocation === request.invocation &&
        Number.isSafeInteger(count) && count >= 0 &&
        markdown === `# Synthetic report\nScope: ${scope}\nInvocation: ${invocation}\nCount: ${count}\n`) {
      return count;
    }
  } catch {
    // Filesystem diagnostics can include the scratch path.
  }
  throw new Error('Invalid report pair');
}

test('rejects a matching sibling pair before either file is read', async (t) => {
  const { request, sibling } = await fixture(t);
  const rendered = await render(sibling, request, 7);
  let reads = 0;
  await assert.rejects(accept(request, rendered, () => { reads++; }), {
    message: 'Unexpected output directory',
  });
  assert.equal(reads, 0);
  await assert.rejects(accept(request, request.directory), { message: 'Invalid report pair' });
});

test('accepts the newly rendered pair from the declared invocation directory', async (t) => {
  const { request, sibling } = await fixture(t);
  await render(sibling, request, 7);
  const rendered = await render(request.directory, request, 3);
  const reads = [];
  const count = await accept(request, rendered, (path, encoding) => {
    reads.push(path);
    return readFile(path, encoding);
  });
  assert.equal(count, 3);
  assert.deepEqual(reads, filenames.map(name => join(request.directory, name)));
});

test('rejects an in-directory pair for a different request context', async (t) => {
  const { request } = await fixture(t);
  const rendered = await render(request.directory, { ...request, invocation: 'run-2' }, 3);
  await assert.rejects(accept(request, rendered), { message: 'Invalid report pair' });
});
