'use strict';

// Synthetic modules only. Both projects collect the same nested test.
const moduleId = 'spec/shared.test.ts';
const titles = ['basket', 'empty', 'has no items'];
const projects = [
  { name: 'synthetic-browser', alias: 'a73f' },
  { name: 'synthetic-server', alias: 'b921' },
];

function observe(modules, nativeStatus) {
  const results = new Map();
  let unresolved = false;

  for (const item of modules) {
    const project = projects.find(({ name }) => name === item?.projectName);
    if (!project || item.moduleId !== moduleId ||
        !Array.isArray(item.titles) || item.titles.length !== titles.length ||
        !titles.every((title, index) => title === item.titles[index])) {
      unresolved = true;
      continue;
    }

    const { alias } = project;
    // A duplicate cannot resolve a previous conflict by arriving last.
    if (results.has(alias) || !['passed', 'failed'].includes(item.state)) {
      results.set(alias, 'unknown');
    } else {
      results.set(alias, item.state);
    }
  }

  const outcomes = projects.map(({ alias }) => ({
    alias,
    state: results.get(alias) ?? 'unknown',
  }));
  const expectedStatus = outcomes.some(({ state }) => state === 'failed') ? 1 : 0;
  return {
    nativeStatus,
    outcomes,
    complete: !unresolved && nativeStatus === expectedStatus &&
      outcomes.every(({ state }) => state !== 'unknown'),
    // No selection comparison exists in this fixture.
    misses: null,
  };
}

module.exports = { observe };
