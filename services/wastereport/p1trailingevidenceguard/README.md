# Synthetic P1 trailing evidence control (#724)

This offline control checks the framing of a standalone JSON report for #655/#391.
The synthetic object is `{"observed":0}` followed by space, tab, CR and LF.
Expect exit 0 and the original bytes. Appending either the second value
`false` or a standalone comma after that same whitespace must give exit 1
and zero stdout bytes. These expectations cover framing only.

From the repository root with Node 22 and npm, reproduce the Platform component run:

```sh
d=services/wastereport/p1trailingevidenceguard
npm_config_offline=true npm_config_audit=false .github/scripts/run-area-tests.sh "$d"
```
