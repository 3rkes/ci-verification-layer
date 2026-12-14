# Synthetic waste-window continuation proof

This offline fixture binds each continuation to a repository ID, the original half-open 30-day UTC interval, and its expected cursor. A mismatched receipt or repeated cursor leaves the previously accepted rows and outstanding cursor intact.

Run Integration discovery from the repository root with Go, a race-capable C toolchain, Node and npm on PATH.

```sh
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off npm_config_offline=true \
  .github/scripts/run-area-tests.sh adapters/ci/wastewindowproof
```

The Go manifest runs vet and race tests. The private npm package runs the same suite uncached with verbose output so Integration lists each case.
