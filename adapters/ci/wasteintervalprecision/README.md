# Waste report interval precision

Run from the repository root with Node and npm installed:

```sh
cd adapters/ci/wasteintervalprecision
npm ci --offline --no-audit --no-fund
npm test
```

The independent synthetic roster names the only candidates under consideration. The synthetic page supplies UTC starts, precision declarations and whole-second durations. The window is exactly 30 days, from 2026-04-01T12:34:56Z inclusive to 2026-05-01T12:34:56Z exclusive. Midnight substitution on the lower date could discard a member. On the upper date it could include an outsider.

Only canonical, calendar-valid UTC second timestamps qualify. Every day-only value stays unresolved, even away from the endpoints. Identical observations count once. Missing or conflicting evidence affects only its candidate. The output contains roster IDs, a subtotal of known in-window durations, and whether every roster member was classified. Completeness applies only to this fixture roster. Durations are small synthetic integers. The subtotal measures observed runtime and makes no waste estimate.

The Integration workflow discovers the private package under adapters and runs its named Node tests. Reproduction uses only local synthetic records and Node standard modules. Hosted verification requires a run for the eventual PR head.
