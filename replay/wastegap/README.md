# Offline waste-report acceptance oracle

From the repository root run `npm --prefix replay test`. Node discovers
`wastegap/oracle.test.js` with the other replay tests. The fixture builders
contain synthetic single-repository job metadata only. They represent already
normalized evidence, with UTC epoch seconds and half-open job-start windows.

An empty cohortReasons list indicates exhaustive roster coverage in this fixture.
durationReasons concerns only known in-window executions. The verified duration
denominator is measured / known. Unresolved starts are counted separately.
A missing page may conceal an unknown number of additional executions.
observedSeconds sums verified executions once, including distinct attempts.
fullSeconds requires both coverage and timing. Unknown is represented by null.

The paired cap controls simulate an independent search of every adjacent
subwindow, including a job absent from the broad search. The tests check local
arithmetic and completeness handling. Provider retention, real history,
production readiness, cost, attribution and realized savings remain unverified.
Actual billing stays unknown. Issue #44 still gates shadow use and selector
savings. This fixture has no production interface or price model.
