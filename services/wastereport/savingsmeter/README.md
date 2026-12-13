# Synthetic savings meter

Call `Compare(selected, candidates)` with one selected run and one manifest per
candidate baseline. Exactly one full-suite run must match repository, revision,
suite configuration, runner class, unit and denominator. Give each run a unique
ID within its repository. Mode values are `selected` and `full`.

Each attempt supplies a nonnegative whole number of runner-seconds or
runner-minutes consumed, including failed work. The denominator is one workflow
run. Provide an independent expected attempt count from a complete manifest.
Attempts are numbered from one. Identical rows count once. Separate retries
count even when they consume equal amounts. A conflict, missing row, unavailable
input, ambiguous baseline or overflowing total yields an unavailable comparison
with a reason and nil amounts.

A complete comparison preserves both run IDs, totals and evidence states.
Its signed delta is baseline minus selected in the original unit per workflow
run. For example, 10 runner-seconds for the baseline and two selected attempts
of 7 each gives -4 runner-seconds per workflow run. An estimated attempt makes
its operand and the overall comparison estimated.

Run the offline tests from this directory with Go 1.23 or later:

    GOWORK=off GOTOOLCHAIN=local GOPROXY=off go test -count=1 ./...

The synthetic fixtures exercise accounting behavior through Compare. Measured
labels describe fixture inputs. Product acceptance requires independent evidence
of manifest completeness, comparable runs and actual customer savings, plus
verification of the waste report's 30-day coverage and 15-minute delivery target.
This module reads no history and produces no charges or billing claims.
