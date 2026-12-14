# Unknown scope and proven nonmembership

This offline Go test declares the comparison cohort as exactly the unit and integration scopes. Each synthetic observation carries measured seconds and optional evidence of its scope. A verified, nonempty scope establishes membership or nonmembership against that declaration. An absent or unverified scope leaves the observation unknown.

| Observation | Scope | Verified | Classification | Measured seconds |
|---|---|---|---|---:|
| control | unit | yes | member | 11 |
| missing | absent | no | unknown | 7 |
| unproved | nightly | no | unknown | 13 |
| nonmember | nightly | yes | nonmember | 17 |

The independent tally covers 4 observations and 48 seconds. The in-cohort control contributes 1 observation and 11 seconds. The 2 unknown observations contribute 20 seconds (7 + 13). Together these retain 3 observations and 31 seconds. Only the verified nightly observation is safely excluded from the comparison (1 observation, 17 seconds). All 48 seconds remain in the measured roster.

From `services/selection`, run `go test -count=1 -v ./wasteunknowncohort` for the named cases. Run `go vet ./...` and `go test -race ./...` for the owning Go module. The fixture uses synthetic observations and the standard library only.
