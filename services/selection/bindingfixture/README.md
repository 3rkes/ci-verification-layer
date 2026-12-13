# Decision and inventory binding fixture

From the repository root with the module's Go 1.23 toolchain installed, run

```sh
(cd services/selection && GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go test -count=1 ./bindingfixture)
```

The selection area job discovers this package through the existing selection module and runs vet and race-enabled tests. The fixture lives entirely in a Go test file.

The trusted toy suite contains alpha and beta. A proposed partition must match the exact repository, evaluated head, runner and inventory version. Each trusted ID must occur exactly once across both lists, and each skipped ID must carry the fixture's recognized rule. At least one ID must be selected, even when every skip has a valid reason. Rejection requires the full toy suite. The positive example illustrates only these checks.

All inputs are repository-owned synthetic values. Zero real tests are selected or skipped by this fixture. Recorded replay, measured savings, miss rates and production readiness are outside its evidence scope.
