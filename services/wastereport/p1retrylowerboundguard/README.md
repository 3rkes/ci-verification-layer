# Synthetic P1 retry lower-bound control

All evidence is synthetic. The standalone checker reads one local JSON object from stdin. Its field names belong to this fixture. All durations are measured integer milliseconds within the observed sample.

| Synthetic measured rows | Independent expected report | Example rejection |
| --- | --- | --- |
| 750 retry, 2500 first, 1250 unknown | Exact null, lower bound 750. Assigning the unknown row first gives 750 retry ms, assigning it retry gives 2000. | Exact 750 asserts one possible outcome as fact. |
| Same durations, all verified first | Exact numeric 0, lower bound 0. Every measured millisecond is attributed. | Exact null loses verified zero. |

From the patched repository root, run the owning Platform discovery script offline:

```sh
npm_config_offline=true npm_config_audit=false npm_config_fund=false bash .github/scripts/run-area-tests.sh services/wastereport/p1retrylowerboundguard
```

Exercise the real negative from the same root. Expect exit 1 with “exact observed retry subtotal”. Replacing the report's exact value with JSON null must exit 0.

```sh
node services/wastereport/p1retrylowerboundguard/guard.cjs <<'JSON'
{"rows":[{"ms":750,"attempt":"retry"},{"ms":2500,"attempt":"first"},{"ms":1250,"attempt":null}],"report":{"lower_ms":750,"exact_ms":750}}
JSON
```
