// Child-only preload. Record a forbidden attempt even if the CLI catches the error.
'use strict';
const Module = require('node:module');
const fs = require('node:fs');
const path = require('node:path');
const net = require('node:net');
const config = process.env.AWS_SHARED_CREDENTIALS_FILE;
const marker = path.resolve('attempt');
function deny(kind) {
  fs.appendFileSync(marker, kind + '\n');
  throw new Error('Unexpected initialization');
}
const read = fs.readFileSync;
fs.readFileSync = function (file, ...rest) {
  if (file === config) deny('credential loader');
  return read.call(this, file, ...rest);
};
net.Socket.prototype.connect = () => deny('transport');
global.fetch = () => deny('fetch');
const load = Module._load;
Module._load = function (id, parent, main) {
  if (parent?.filename === path.join(__dirname, 'cli.cjs')) {
    if (id !== './synthetic.json') deny('unexpected CLI module');
    fs.appendFileSync(path.resolve('loads'), 'fixture\n');
  }
  return load.call(this, id, parent, main);
};
