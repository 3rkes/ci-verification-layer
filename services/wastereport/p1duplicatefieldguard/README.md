# Synthetic P1 duplicate-field control

This isolated specimen exercises the raw JSON field boundary in the proposed
standalone evidence path. The fixture-local version carries one coverage value
in each of projection and verification. The test table pins raw wire spellings,
expected diagnostics and a single accepted rendering. Each rejected input must
exit 1 with empty stdout before the specimen can render.

From the repository root, with Node, npm and Python 3 available, reproduce offline:

```sh
npm_config_offline=true npm_config_audit=false npm_config_fund=false bash .github/scripts/run-area-tests.sh services/wastereport/p1duplicatefieldguard
```

Expect seven named synthetic passes and zero skips.
