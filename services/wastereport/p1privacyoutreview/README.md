# Offline privacy control for waste-report outputs

The fixture models one timed, unpriced job in a partially observed cohort.
One row of 13 seconds gives a measured subtotal of 13, timed coverage of
1/1 and priced coverage of 0/1. Full count, full duration and billing are
unknown. The text and JSON expectations each encode those facts independently.

The source for the public field names, units and unknown representations is
`services/wastereport/exactdurationrender/render.go` at commit
`963b64ac7cd5a4301f150ea1ff37e120350ff167` (blob
`4162a725968aa5f73a42bdfcaebaa2610163224d`). The proposed identity boundary is
described in `docs/waste-evidence-handoff-proposal.md` at the same commit
(blob `9a32d0757b52b42c2af898898b79f54f8aff0f77`).

Run from the repository root using the platform suite's component discovery:

```sh
npm_config_offline=true npm_config_audit=false npm_config_fund=false .github/scripts/run-area-tests.sh services/wastereport/p1privacyoutreview
```

All five named cases must pass with zero skips. The three leak cases each
mutate a single in-memory sink once per private identifier. JSON mutations
use escaped member names to exercise decoded content inspection. The
malformed-input case places a private value in the duration field and checks
the entire refusal response. This test-only model exercises the synthetic
privacy oracle. Production renderer integration is outside its scope.
