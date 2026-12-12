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
