# Omitted workflow groups

From the repository root, run the standalone synthetic fixture offline:

```sh
cd cli/wasteomittedgroups
node report.cjs
node report.cjs --json
node --test --test-reporter=spec
```

Scope `s01` has three independently listed workflows. The fixture binds each proposed row to a synthetic observation by scope, identity and minutes. A measured zero survives validation. Missing or ambiguous evidence leaves the workflow unresolved and the total unknown. An inconsistent roster proof withholds the exact expected count while preserving independently verified observations.

The existing Integration manifest scan discovers this private package and runs its named tests via npm. The lockfile has zero external dependencies. This acceptance fixture exercises fixed synthetic observations only. It has no collection, runtime reporting, billing, or savings calculation.
