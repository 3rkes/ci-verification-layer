# Full-suite-only selector fixture

Resolve accepts raw configuration bytes and always returns full-suite mode, an
unset cutoff, and shadow disabled. It ignores every field. Missing, malformed,
wrong-typed, and well-formed inputs all have the same outcome.

From the repository root with Go 1.23 installed, run the synthetic cases offline:

```sh
(cd services/selection && GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go test -count=1 ./configfixture)
```

These cases exercise the isolated fixture only. They provide no recorded replay,
measured savings, or evidence for production policy or live activation.
