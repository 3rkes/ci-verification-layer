const target = { role: 'target', repoId: 'r_A09', total: 17 };
const control = { role: 'control', repoId: 'r_a09', total: 17 };

const pass = {
  accepted: true,
  dispatches: [
    { role: 'target', repoId: 'r_A09' },
    { role: 'control', repoId: 'r_a09' },
  ],
};
const reject = { accepted: false, dispatches: [] };

export const cases = [
  ['exact issued pair with equal totals', { records: [target, control] }, pass],
  ['record order does not assign roles', { records: [control, target] }, pass],
  ['distinct repositories exchanged between roles', { records: [
    { ...target, repoId: 'r_a09' }, { ...control, repoId: 'r_A09' },
  ] }, reject],
  ['control resolves to target repository', { records: [target, { ...control, repoId: 'r_A09' }] }, reject],
  ['target resolves to control repository', { records: [{ ...target, repoId: 'r_a09' }, control] }, reject],
  ['repository display alias', { records: [target, { ...control, repoId: 'sample/control' }] }, reject],
  ['padded repository ID', { records: [target, { ...control, repoId: 'r_a09 ' }] }, reject],
  ['unknown role alias', { records: [target, { ...control, role: 'baseline' }] }, reject],
  ['repeated target record', { records: [target, target] }, reject],
  ['missing control', { records: [target] }, reject],
  ['third conflicting record', { records: [target, control, { ...control, repoId: 'r_A09' }] }, reject],
  ['multiple candidate IDs', { records: [target, { ...control, repoId: ['r_a09', 'r_A09'] }] }, reject],
  ['conflicting identity field', { records: [target, { ...control, repository: 'r_A09' }] }, reject],
  ['missing repository ID', { records: [target, { role: 'control', total: 17 }] }, reject],
  ['null second record', { records: [target, null] }, reject],
];
