# Advisory revision fixture

From the repository root run `npm_config_offline=true bash .github/scripts/run-area-tests.sh services/shadow/advisoryrevise`.
The local runner discovered `services/shadow/advisoryrevise/package.json` and reported 4 tests, 4 passed, 0 failed and 0 skipped.

The fixture consumes normalized synthetic observations for one PR in memory. Counts become complete only on matching comparison evidence. The historical decision retains observed miss occurrences across stale and repeated deliveries. The fixture has no check writer. Coverage is limited to advisory state transitions and supplies no live replay or production metrics.
