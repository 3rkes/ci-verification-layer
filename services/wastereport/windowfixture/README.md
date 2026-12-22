# Synthetic 30-day waste attribution window

Run from the repository root with Python 3.11 or later (standard library only).

    python3 -I -B services/wastereport/windowfixture/test_window.py -v

This fixture assigns the entire attempt to its completion instant in the UTC
interval [2026-03-02 00:00:00, 2026-04-01 00:00:00). Rows one second before
the start and exactly at the end are excluded. Offset timestamps exercise both
edges. Within this single synthetic repository, run and attempt identify a
record. One identical redelivery counts once, a retry counts separately, and
conflicting evidence for one attempt raises an error.

Expected ledger: three attempts, 17 runner-minutes total, 10 labeled unrelated
and 7 explicitly unassigned. These invented labels exercise arithmetic only.
The tests do not validate provider history, the production calculation, actual
waste or savings, or report delivery time.
