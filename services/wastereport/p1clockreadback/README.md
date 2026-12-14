# Synthetic P1 final readback clock

One clock tick is one millisecond. Both invocations write the same synthetic
text and JSON to fresh local files, flush both, sync their directory, then
read and check each file. All elapsed times are scripted. The clock starts
at a nonzero offset before output work.

| Synthetic endpoint (elapsed ms) | At the limit | One tick under |
| --- | ---: | ---: |
| Second write | 899990 | 899990 |
| Text checked | 899991 | 899991 |
| Final JSON checked | 900000 | 899999 |
| Expected strict budget decision | Reject | Accept |
| Decision if stopped at second write | Accept (false pass) | Accept |

From the patched repository root on Linux with Node 22+ and npm:

```sh
npm_config_offline=true npm_config_audit=false npm_config_fund=false \
  .github/scripts/run-area-tests.sh services/wastereport/p1clockreadback
```

The Platform dispatcher discovers the package manifest and runs both cases.
This fixture exercises the timing boundary only. It supplies its own valid
report contents and makes no production latency or benchmark claim.
