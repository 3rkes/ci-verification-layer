# Replay recorded selections

Run `node replay/replay.js replay/fixtures/history.json` from the repository root.
The shadow CI job runs the same CLI on a two-PR synthetic history via the component test suite.
A successful comparison exits 0. A newly missed failed observation prints the complete report and exits 1. Invalid evidence exits 2 with a diagnostic and no metrics.

Supply the same local history format for another comparison. Each PR and run ID pair identifies one complete full run. The recorder supplies an independent inventory of canonical test IDs, a completeness flag, and every observation including retries. Normalize test errors to failed. Observation IDs must be unique within a run. Compare baseline and candidate decisions recorded for that same revision and inventory. Each test needs an explicit run or skip decision per side, including a reason for every skip. A full-suite decision expands to run for each inventory entry. This offline comparison consumes selector outputs and requires no service or credentials.

Skipped tests count once per run and side. Estimated minutes saved sum the observed test durations of all omitted executions, including retries. This estimates aggregate test time. Wall-clock savings and billed minutes require separate measurements. Each failed observation produces a separate miss with the provisional shadow fields test_id and flaky, plus PR, run and observation identity. A passing retry leaves earlier misses intact.

## Public history survey (#44)

From the repository root, run `python3 replay/survey.py replay/public-survey.json` to summarize the committed snapshot offline. Pass a fresh filename to collect a new snapshot. A rerun resumes from completed repositories. Use `python3 -B -m unittest discover -s replay -p test_survey.py` for the synthetic survey tests.

The manifest covers two repositories per launch language. Each capture uses the latest 100 closed PRs ordered by creation date and the first 100 repository-wide Actions artifacts. The PR range gives inclusive endpoints with gaps. The SHA-256 digest covers Python's default JSON encoding of sorted [PR number, base SHA, head SHA] tuples so a later reader can detect changes to the sample. Live indexes move over time.

The collector counts exact PR head matches, then looks for unexpired artifact names containing junit, test-result, test-report, pytest or go-test. If present it samples the archive response status for the first match without reading its body or following redirects. Names are discovery hints. Merge-commit runs, differently named reports and other publication channels may require further investigation. An inaccessible or unmatched report leaves outcomes, retries, test durations, changed paths and coverage unverified.

Only aggregate counts, source queries, capture times, revision digests and PR range endpoints are retained. No redistribution permission for individual test records is assumed. Requests are anonymous, sequential and spaced by at least one second. After a rate limit, resume with the same snapshot after the server's reset time.

A measured comparison requires a complete independent test inventory and observations for the same exact run, attempts and PR revisions in both arms plus the production #4 selector decisions. This discovery snapshot cannot supply a comparison. The #33 simulated bootstrap and the harness fixture remain synthetic.

### Revision-level discovery sample

Run `python3 -B replay/check_sample.py replay/check-sample.json` to summarize the pinned sample offline, or pass a new filename for a fresh inspection. It uses the highest numbered PR from each original range and records the PR's base, head and GitHub-reported merge SHA. For each distinct head/merge SHA it requests the first 100 check runs across attempts and counts populated summaries. The manifest distinguishes inspected entries from API totals. Check summaries, external check links and annotations are not archived.

The artifact index scan accepts every name, matches the workflow run's exact head SHA against the two inspected revisions, counts expiration flags, and probes one unexpired match per repository. A 302 records an archive redirect only. The collector stops at that response under the GitHub API-only access limit. It never reads the archive or follows its location. The index is a moving, retention-limited window and an empty match does not establish that a run never produced an artifact. A check summary or matching artifact alone supplies neither an independently complete inventory nor test trial outcomes and durations. No measured PRs are added by this pass.

This sample requires at most 30 anonymous requests (five per repository), spaced at least one second apart. A quota or secondary-limit response stops collection; keep completed rows and resume after reset. Run all synthetic collector tests with `python3 -B -m unittest discover -s replay`.

### Embedded summary screen

Run `python3 -B replay/summary_screen.py` for a fresh anonymous screen of the eight revision pages with populated summaries. The committed result is in `summary-screen.json`. The collector checks the returned head SHA, unique check IDs within each page and the prior populated count. The previous sample pinned revisions and counts only; the current snapshot pins individual check IDs as well. Counts alone cannot detect replacement of an earlier check by another. Look up a particular identity at `GET /repos/{repository}/check-runs/{id}`.

All 69 populated summaries were screened in memory. Of these, 39 contained an outcome word, zero matched the supported test identity patterns, and zero matched the elapsed-time patterns. No independently verified test trial qualified. The screen recognizes common JUnit, pytest, Jest and Go markers; other encodings may escape detection. Even a summary with all three hints requires independent confirmation of the full inventory, run/attempt identities and a duration and outcome for each trial, including retries.

Stop expanding the summary sample. A bounded next decision is whether to permit inspection of **one** anonymously redirected GitHub Actions artifact from the four repositories with observed 302 responses. Limit that decision to a named, report-like artifact with verified PR linkage, explicit handling and retention limits. The earlier archive status probes establish redirect behavior only; archive availability and contents remain unknown.

### Offline report intake

`report_intake.receive(deliveries, payload, binding, inventory)` is an in-memory boundary. Its caller must independently establish the repository, PR base/head, tested head, Actions run and attempt, artifact ID, exact filename and payload SHA-256, plus the full roster of (test identity, trial number) pairs. A digest supplied by the report itself cannot establish provenance. This version accepts head runs only. The caller owns the delivery map over its intake session. Repeated identical deliveries are idempotent and conflicting reuse of an artifact identity fails. Failed retries retain separate trial numbers.

Supported inputs are a UTF-8 JSON array of explicit test_id/trial/outcome/duration_ms rows or a single JUnit testsuite with name/trial/time on each testcase and at most one failure or error child. JUnit times are seconds with millisecond precision. The narrow profile rejects unsupported retry encodings, skipped cases, and ambiguous names or times. Either format may arrive as the sole named regular file in a stored or deflated ZIP. Both the archive transport and the actual expanded XML/JSON member are independently limited to 5,000,000 bytes; a bare report has the same ceiling, expansion to 32:1, structure depth to three, and the roster to 1,000 trials. Pass a binary stream for bounded reads. The one-report pilot rejects a second distinct delivery for the same repository/PR in the shared delivery map before reading it. Downstream collection must maintain its aggregate budget across workers, retries and sessions; this offline seam has no configured numeric aggregate cap. Parsing performs no network access or disk extraction. Only the normalized provenance and observations enter the delivery map; the caller must discard the input bytes.

Run `python3 -B -m unittest discover -s replay` to exercise the intake entry point with synthetic inputs. This parser adds no real PR evidence.
