# Synthetic paged capture

From this directory run `node capture.mjs` to emit the UTF-8 JSON capture with one trailing LF. Run `node --test capture.test.mjs` for the [named Integration tests](capture.test.mjs). From the repository root, run `npm_config_offline=true .github/scripts/run-area-tests.sh adapters/ci/wastetimingcapturerehearsal` for scoped manifest discovery.

The separate, hand-authored evidence.json supplies a retention attestation and expected roster for synthetic/rehearsal over [2026-04-01T00:00:00Z, 2026-05-01T00:00:00Z). Compare execution identity by workflow, run, attempt and job within that repository. Count by job start in UTC.

| Workflow/run/attempt | Job seconds | Gross seconds | Retry seconds |
| --- | --- | ---: | ---: |
| build/b1/1 | compile 60, lint 25 | 85 | 0 |
| build/b1/2 | compile 30, lint 10 | 40 | 40 |
| check/c1/1 | unit 45 | 45 | 0 |
| audit/a1/1 | scan 0 | 0 | 0 |
| Total (six unique jobs) | | 170 | 40 |

Both build/b1/1 jobs start at the inclusive boundary. The second delivery of compile contributes zero additional seconds. The 90-second check/c2/1 job starts at the exclusive boundary and is excluded. Only the final empty page attests exhaustion. Retry seconds are included in gross seconds.
