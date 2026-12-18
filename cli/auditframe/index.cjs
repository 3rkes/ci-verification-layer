'use strict';

const { Buffer } = require('node:buffer');

function encodeFrame(sections) {
  if (!Array.isArray(sections)) {
    throw new Error('INVALID_FRAME');
  }

  const ids = new Set();
  const records = [];
  for (const section of sections) {
    if (section === null || typeof section !== 'object' || Array.isArray(section)) {
      throw new Error('INVALID_FRAME');
    }
    const { id, text } = section;
    if (typeof id !== 'string' || id.length === 0 || typeof text !== 'string' || ids.has(id)) {
      throw new Error('INVALID_FRAME');
    }
    ids.add(id);
    records.push({ id, text });
  }

  return Buffer.from(JSON.stringify({ version: 1, sections: records }) + '\n', 'utf8');
}

module.exports = { encodeFrame };
