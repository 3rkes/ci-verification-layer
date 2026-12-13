# Independent snapshot inventory

From the repository root, run the shadow workflow's discovery script offline:

```sh
npm_config_offline=true bash .github/scripts/run-area-tests.sh services/safetynet/inventoryfixture
```

The script discovers the package manifest and runs the nine cases with Node's
built-in test runner. It requires Node.js 22 or newer and npm. The package has
no external dependencies. A failed assertion exits nonzero.

The inventory fixes the expected (test ID, attempt) keys before observations are
read. A separate terminal record must match the repository, run and tested
revision. The snapshot's own completion claim carries no weight. A passing retry
covers only its own attempt. A complete history can include failures.

These synthetic examples check evidence coverage. They assume the inventory and
terminal record are trustworthy and do not authenticate events, verify reported
outcomes, exercise the production observer, or measure misses or savings.
