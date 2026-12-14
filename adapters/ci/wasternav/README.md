# Offline next-page route fixture

From the repository root:

```sh
cd adapters/ci/wasternav
GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOSUMDB=off go vet ./...
GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOSUMDB=off go test -race -count=1 -v ./...
```

The two-page fixture uses only in-memory symbolic route labels. It resolves the one declared relative next-page label within its fixed synthetic repository route. An ambiguous origin, a different repository or route, or an invalid or repeated continuation yields partial status without issuing another request for that continuation. A missing approved page is distinct from explicit exhaustion. Tests compare the exact recorded request sequence and fixed diagnostics; partial results have no certified total and an exhausted empty result has a verified zero.

The page counts are fixed synthetic inputs. This is not URL parsing, HTTP behavior, real provider access, or production collection. No credentials, network or workflow changes are involved.
