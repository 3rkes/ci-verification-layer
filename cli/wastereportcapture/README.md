# Synthetic capture validation

From the repository root, with Go 1.23 or later:

    cd cli/wastereportcapture
    CGO_ENABLED=0 GOPROXY=off GOTOOLCHAIN=local go build -o /tmp/issue383-capture .
    env -i GITHUB_TOKEN=INERT_CAPTURE_TEST_SENTINEL /tmp/issue383-capture > /tmp/issue383-capture.json

The command emits a CLI-local validation artifact on stdout. The only acquisition path is a fixed in-memory RoundTripper passed directly to the adapter-local ListJobAttempts. The fixed UTC window includes November 1, 2026 and excludes December 1. Selection uses job start, so both seconds of the retry count.

The independent expected roster comes from #283 transcript blob afed28c20367ec4b3e35a30bf7068bef6f284b97. The adapter's numeric fixture maps r/w/old to fixture/one, wf, run 1; first/second to attempts 1/2; build/missing/reversed to jobs 1/2/3. Only the job deliveries are replayed, grouped by the reader's attempt-specific pages. First/build appears twice and contributes 61 seconds once. Second/build contributes 2 seconds. First/missing has no end. First/reversed retains its start and typed invalid_interval. These two unknowns leave full duration unknown. No prices are supplied.

From the repository root run the existing Integration dispatcher locally:

    GOPROXY=off GOTOOLCHAIN=local npm_config_offline=true bash .github/scripts/run-area-tests.sh cli/wastereportcapture

The hosted Integration command is .github/scripts/run-area-tests.sh cli plugins githubapp adapters. It discovers go.mod (vet and race tests) and package.json (the real CLI acceptance case). The acceptance test runs the binary from a temporary directory with an environment containing only an inert sentinel and checks the exact roster and summary independently of the fake pages.

One local Linux synthetic run took 0.00794 seconds from launching the prebuilt binary through flushing and syncing its JSON file. The subprocess inherited no source descriptors, used null stdin, ran with file opens denied and socket creation fatal, and exited 0. Four reader calls reached the fake transport. This measurement excludes compilation. Customer timing, product readiness and the under-15-minute claim remain unverified.
