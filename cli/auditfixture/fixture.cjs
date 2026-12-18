'use strict';

function dispatch(argv, fixtures, consume) {
  if (!Array.isArray(argv) || argv.length !== 2 || argv[0] !== '--fixture') {
    return 2;
  }

  const alias = argv[1];
  if (typeof alias !== 'string' || !(/^[A-Za-z0-9]/.test(alias) && !/[^A-Za-z0-9_-]/.test(alias)) || !fixtures.has(alias)) {
    return 2;
  }

  consume(fixtures.get(alias));
  return 0;
}

module.exports = { dispatch };
