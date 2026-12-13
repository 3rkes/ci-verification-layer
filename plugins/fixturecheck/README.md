# Fake runner sink failure

From the repository root, run `python3 -I plugins/fixturecheck/test_sink_failure.py -v`.
To inspect a single run, use `python3 -I plugins/fixturecheck/fake_runner.py failed write-error`.

The fake runner prints each test name, attempt number and native status to stdout.
The last retry decides the native exit (0 for passed, 1 for failed). The synthetic
sink writes event receipts and diagnostics to stderr. The test checks both native
exits with the sink disabled, healthy, failing at initialization, and failing
on its second write after one receipt. All eight runs check exact output bytes.

This offline fixture exercises only the repository-owned runner and synthetic
sink. Production plugins, event schema conformance, transport, persistence and
customer CI are outside its evidence.
