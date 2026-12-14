# Synthetic P1 acceptance boundary

Design review for #728. The invented summary describes the standalone report.
Only its text and JSON artifacts count as P1 evidence. Copying a value into a
spreadsheet is a reader action. This control reads metadata and writes no report.

| Synthetic review case | Expected verdict |
| --- | --- |
| Bundled text and JSON summary | Accept |
| Same summary claiming an additional CSV artifact | Reject on artifact formats |
| Same summary also counting a copied spreadsheet cell | Reject on P1 evidence |

From the patched repository root, run the Platform discovery script offline:

```sh
npm_config_offline=true npm_config_audit=false npm_config_fund=false bash .github/scripts/run-area-tests.sh services/wastereport/p1copyexportguard
```

Expect three named passes and zero skips. Both rejection cases invoke the same
review as the accepted summary and check the reason for failure.
