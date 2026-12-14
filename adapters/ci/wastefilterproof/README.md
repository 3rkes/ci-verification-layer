# Logical request scope proof

From this directory run `npm ci --offline --ignore-scripts --no-audit --no-fund` and `npm test`. The included Standard Integration dispatcher can discover this nested package and run its named TAP cases. Hosted evidence requires the Integration job log for the exact proposed commit.

This standalone synthetic fixture checks whether verified exhaustion applies to the requested repository and half-open UTC window. Its logical filter labels describe canned requests. An explicit empty filter list records an unfiltered request. Missing evidence or any filter leaves the repository-wide total unknown. The subtotal sums only independently verified in-window job minutes, even when the enumeration cannot establish coverage.

The fixture assumes observation validity and pagination verification as inputs. It exercises neither network pagination nor the history client and defines no provider or report interchange format. These cases establish no customer results, billing, or savings.

Both scopes must contain the same synthetic `owner/repo` identifier. Each segment uses lowercase ASCII letters or digits with optional single internal hyphens. Endpoints use whole-second UTC `YYYY-MM-DDTHH:mm:ssZ`. Each must round-trip to the same calendar date and time, with start strictly before end. A complete result carries `kind: 'complete'` and the verified total. Missing, invalid, mismatched, filtered, or unexhausted scope returns `kind: 'partial'`, the independently observed subtotal, and `total: null`.

To run the included dispatcher offline from the repository root:

```sh
npm_config_offline=true npm_config_ignore_scripts=true npm_config_audit=false npm_config_fund=false \
  bash .github/scripts/run-area-tests.sh adapters/ci/wastefilterproof
```
