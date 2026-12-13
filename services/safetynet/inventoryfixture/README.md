# Independent snapshot inventory

From the repository root, run `python3 -I -B services/safetynet/inventoryfixture/check.py`.
Only Python 3 and its standard library are needed. A mismatch exits nonzero.

The inventory fixes the expected (test ID, attempt) keys before observations are
read. A separate terminal record must match the repository, run and tested
revision. The snapshot's own completion claim carries no weight. A passing retry
covers only its own attempt. A complete history can include failures.

These synthetic examples check evidence coverage. They assume the inventory and
terminal record are trustworthy and do not authenticate events, verify reported
outcomes, exercise the production observer, or measure misses or savings.
The shadow workflow discovers component manifests, so this standalone script
requires the explicit command above.
