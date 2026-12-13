# Attempt lineage comparison controls

From the repository root, run the fixture with Python 3.7+ (standard library only).

```sh
python3 -I services/shadow/lineagefixture/controls.py
```

Each synthetic report supplies a completeness flag. The comparison binds every row to the expected repository, decision, head, run and run attempt. Within that scope a test ID and retry ordinal identify one execution. Each control checks the exact set of missed execution IDs or an unknown result before printing its count or `unknown`. A mismatch exits nonzero.

These controls exercise a local fixture oracle. They provide no evidence about production ingestion, actual report completeness, savings or miss rates.

Shadow CI discovers the local package manifest and invokes the same Python entry point through npm. To reproduce this component's manifest discovery and all 13 controls offline from the repository root, run

```sh
npm_config_offline=true bash .github/scripts/run-area-tests.sh services/shadow/lineagefixture
```
