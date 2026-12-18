'use strict';

function unavailable() {
  return { state: 'unavailable', records: [], missingKeys: [] };
}

// The synchronous fake returns a normalized record or null/undefined for a miss.
// Distinct requested keys bound the read count. There is no cloud or API cap.
function assembleFixtureBatch(mode, fakeReader, keys) {
  if (mode !== 'fixture' || typeof fakeReader !== 'function' ||
      !Array.isArray(keys) || keys.length === 0) {
    return unavailable();
  }

  const records = [];
  const missingKeys = [];
  for (const key of new Set(keys)) {
    let record;
    try {
      record = fakeReader(key);
    } catch {
      return unavailable();
    }
    if (record == null) {
      missingKeys.push(key);
    } else {
      records.push(record);
    }
  }

  return { state: missingKeys.length ? 'partial' : 'complete', records, missingKeys };
}

module.exports = { assembleFixtureBatch };
