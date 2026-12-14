# Synthetic commit and change provenance

All counts below are synthetic. The commit roster contains three observed agent commits and one observed human commit. Each control independently declares its change roster. An unresolved squash can name a possible source without establishing membership.

| Control | Unit | Total | Agent | Human | Mixed | Unknown |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| All controls | commit | 4 | 3 | 1 | 0 | 0 |
| Separate units | change | 2 | 1 | 1 | 0 | 0 |
| Mixed | change | 1 | 0 | 0 | 1 | 0 |
| Unresolved squash | change | 1 | 0 | 0 | 0 | 1 |
| Missing source observation | change | 1 | 0 | 0 | 0 | 1 |
| Agent, human and unobserved source | change | 1 | 0 | 0 | 0 | 1 |

Run offline from the repository root.

```sh
(cd services/selection && go test -race -count=1 -run '^TestCommitVsChangeProvenance$' ./wastechangeunits)
```

Hosted Selection runs the same package through `.github/scripts/run-area-tests.sh services/selection services/model`.
