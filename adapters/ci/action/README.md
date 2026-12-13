# Offline GitHub Actions fixture

The composite Action emits an advisory JSON comparison for the fixed two-test fixture. It observes the commit in the runner workspace with Git. Leave checkout on the revision used by the ordinary job. On a pull-request merge checkout, supplying the PR head leaves comparison incomplete.

The fixture always models the same synthetic run and immutable inventory. Git HEAD, the PR event head, the decision head and the workflow run SHA must agree. The run ID and attempt come from the workflow context. The decision ID and head come from the fixture decision inputs. Only `fixture/selected` would run under the synthetic decision. Each report carries the tested commit, decision ID, run ID, attempt number as a string, a terminal full-suite flag and an array of [test ID, positive attempt number, outcome] rows. Outcomes are passed, failed, error and skipped. Pass all deliveries in receipt order on each invocation. The summary counts distinct observed failed or errored omitted attempts. Identical redeliveries count once. A conflicting or foreign delivery leaves comparison incomplete. The fixed fixture format is local to this example.

Run `python3 -I adapters/ci/action/test_entry.py` from the repository root. The example workflow keeps the ordinary suite as an unconditional step and uses its exit status. The example lives here so it can be reviewed without activating a workflow.

## Issue #12 acceptance

The fixture exercises the composite Action shell entry point locally. Production composition of the Go CI interface, CLI packaging, provider-backed revision-bound diffs and run results, advisory check publication and a GitHub-hosted example run remain open. No fixture result establishes a measured miss rate or authorizes selection.
