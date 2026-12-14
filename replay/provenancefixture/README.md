# Synthetic replay provenance

From the repository root, run `npm_config_offline=true .github/scripts/run-area-tests.sh replay/provenancefixture`. The shadow job discovers the same package under replay. The local runner reported 20 tests, 20 passed, 0 failed and 0 skipped.

The manifest and expected identity are team-authored synthetic records. Identifiers are compared exactly, including opaque attempt and shard strings. The checks establish local field agreement only. They do not acquire evidence, inspect artifacts, establish replay eligibility or measure shadow performance.
