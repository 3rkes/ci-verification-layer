// Compare the recorded fields against an independently supplied fixture identity.
const fields = [
  'checkoutTree', 'eventBase', 'eventHead', 'runner', 'runId', 'attemptId',
  'inventoryOrigin', 'jobId', 'shardId'
];

function mismatchedFields(manifest, expected) {
  return fields.filter(field =>
    !manifest || !Object.hasOwn(manifest, field) ||
    !expected || !Object.hasOwn(expected, field) ||
    typeof expected[field] !== 'string' || expected[field].trim() === '' ||
    manifest[field] !== expected[field]
  );
}

module.exports = { mismatchedFields };
