# Waste history access fixture

From the repository root, run the offline Go tests with

```sh
(cd adapters/ci/wasteaccess && GOWORK=off GOPROXY=off GOTOOLCHAIN=local go test -count=1 -v ./...)
```

Classify compares the requested numeric repository ID with the ID bound to a synthetic response. A 404 leaves repository existence undisclosed. A 403 needs an explicit Actions-read denial or rate-limit signal to diagnose the cause. A 429 indicates a rate limit. Only a complete 200 with an explicit nonnegative run count establishes history. Retry, transport failure, incomplete history and absent evidence leave history unknown.

The classifier accepts fixture values in memory and returns a fixed diagnostic. It has no credential input, provider client, logger or storage. The tests check repository binding, classification and that even a transport error accompanying a valid empty result is never rendered. There is no alternate endpoint, permission probe or grant path.

Production response decoding, repository attribution, pagination completeness, installation permissions and report integration are unverified. These fixtures measure no CI minutes, cost, billing or savings. Issue #44 still gates shadow use and selection savings.
