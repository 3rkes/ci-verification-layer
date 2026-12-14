# Target and control artifact receipts

Offline synthetic fixture for issue #590, based on `f44fe7f0b62ce4d9a620a1bc873d52c2c993f7bf`. The target and control share run, attempt and job IDs, display names, artifact contents and a synthetic timestamp. Their immutable synthetic repository IDs differ. They do not use repository names as identity. The roster keys each job by the exact repository, run, attempt and job tuple.

Each issued invocation returns a receipt function bound to one roster entry. The function checks all four identity fields and the invocation ID against the issued values. The fixture assumes the supplied identity metadata is trustworthy. It exercises matching in memory and does not authenticate artifacts or collect CI history.

From the repository root with Node 22 and npm already available, run `npm --prefix adapters/ci/wastecontrolnamespaces test`. No install step is needed.

Expected result: all six named tests pass. Both qualified jobs survive, both own artifacts match, both swaps fail, and changing or omitting any identity field fails.
