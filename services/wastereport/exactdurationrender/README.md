# Exact duration renderer

Call `exactdurationrender.Render(Projection)` to get both views of the same normalized input. From this module directory, run either CLI view offline with Go 1.23:

```sh
GOTOOLCHAIN=local GOPROXY=off go run ./cmd/render fixtures/november.json text
GOTOOLCHAIN=local GOPROXY=off go run ./cmd/render fixtures/november.json json
```

The local fixture represents the [pinned synthetic transcript](https://github.com/3rkes/ci-verification-layer/blob/967065433d320730ae1d9904b14d894bfbefae89/api/history/transcript.json). Five deliveries from the half-open November UTC window have already been normalized to four executions. The retry contributes its full two seconds. A missing measurement uses null. Timed and priced coverage use observed rows as their denominator. Pricing coverage requires both a measured duration and a pricing flag. A partial window has an unknown full cohort total. Actual billing remains unknown throughout.

Run the [platform job’s discovery script](https://github.com/3rkes/ci-verification-layer/blob/967065433d320730ae1d9904b14d894bfbefae89/.github/workflows/ci-platform.yml#L13-L25) from the repository root:

```sh
GOTOOLCHAIN=local GOPROXY=off GOFLAGS='-v' .github/scripts/run-area-tests.sh services/wastereport/exactdurationrender
```

Discovery runs Go vet and race-enabled tests. TestSnapshots covers November, both empty states, and partial observed rows with an untimed pricing flag. TestRejectChangedSnapshots checks that both views reject altered seconds, per-job minute rounding, and dropping an unknown execution.
