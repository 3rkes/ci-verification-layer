import { forward, reversed, substituted } from './corpus.js';
import { observe, verdict } from './ledger.js';

for (const pages of [forward, reversed, substituted]) {
  console.log(verdict(observe(pages)));
}
