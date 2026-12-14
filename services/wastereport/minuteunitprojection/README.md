# Minute and unit projection

Each synthetic fixture entry is one independently measured attempt in whole
seconds. Include retries as separate entries. A nil measurement leaves the
report incomplete and unpriced. Known seconds and minutes remain available as
subtotals. Minutes are displayed as an exact decimal when it terminates and as
a reduced fraction otherwise.

In the two-job fixture, 61s + 2s gives 63s / 1.05 observed minutes. The supplied
synthetic rule rounds each attempt up in blocks of 60 seconds, yielding 2 + 1
= 3 modeled units. Modeled units have no duration, price, or savings meaning.
An absent rule or missing measurement leaves modeled units unavailable.

With Go 1.23 and a race-capable toolchain, run the scoped offline check from
the repository root:

```sh
GOTOOLCHAIN=local GOPROXY=off .github/scripts/run-area-tests.sh services/wastereport/minuteunitprojection
```

The [platform job](https://github.com/3rkes/ci-verification-layer/blob/967065433d320730ae1d9904b14d894bfbefae89/.github/workflows/ci-platform.yml)
discovers this module and runs go vet and race-enabled tests.
[Local TestProjection cases](projection_test.go) are Exact61Plus2, Zero,
Mixed, Unknown, Retry, and NoModel.
