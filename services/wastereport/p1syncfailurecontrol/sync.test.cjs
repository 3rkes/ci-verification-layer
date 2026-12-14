const test = require('node:test');
const assert = require('node:assert/strict');

const prior = { text: 'prior\n', json: '{"report":"prior"}\n' };
const interrupted = { text: 'interrupted\n', json: '{"report":"interrupted"}\n' };
const clean = { text: 'clean\n', json: '{"report":"clean"}\n' };

// In-memory file staging and accepted-pointer history for synthetic generations.
class FakeWriter {
  files = new Map([['g1', { ...prior }]]);
  pointers = ['g1'];
  events = [];

  write(id, format, bytes) {
    this.events.push('write ' + format);
    this.files.get(id)[format] = bytes;
  }

  syncFile(id, format) {
    this.events.push('sync ' + format);
    if (id === 'g2' && format === 'json') {
      throw new Error('synthetic JSON file sync failure');
    }
  }

  accept(id) {
    this.pointers.push(id);
  }
}

function publish(writer, id, pair) {
  writer.files.set(id, {});
  for (const format of ['text', 'json']) {
    writer.write(id, format, pair[format]);
    writer.syncFile(id, format);
  }
  writer.accept(id);
}

function interrupt(writer) {
  assert.throws(() => publish(writer, 'g2', interrupted),
    { message: 'synthetic JSON file sync failure' });
}

test('synthetic JSON file sync failure preserves accepted pointer and prior bytes', () => {
  const writer = new FakeWriter();
  interrupt(writer);
  assert.deepEqual(writer.events, ['write text', 'sync text', 'write json', 'sync json']);
  assert.deepEqual(writer.files.get('g2'), interrupted);
  assert.deepEqual(writer.pointers, ['g1']);
  assert.deepEqual(writer.files.get('g1'), prior);
});

test('synthetic clean generation publishes a fresh pair after interrupted staging', () => {
  const writer = new FakeWriter();
  interrupt(writer);
  publish(writer, 'g3', clean);
  assert.deepEqual(writer.pointers, ['g1', 'g3']);
  assert.deepEqual(writer.files.get(writer.pointers.at(-1)), clean);
  assert.deepEqual(writer.files.get('g1'), prior);
});
