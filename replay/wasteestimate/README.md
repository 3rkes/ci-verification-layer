# Parallel test work and retry time

From the repository root, run `node replay/wasteestimate/report.js` to print the
synthetic example. Run `.github/scripts/run-area-tests.sh replay` for the normal
replay suite, or `node --test replay/wasteestimate/report.test.js` for this fixture.

The first job spans seconds 0–90. Test A runs from 15–75 and B from 30–90,
so they contribute 120 seconds of aggregate work. Keeping B alone models 60
seconds of work. That sum alone leaves the modeled job finish unknown. In the
separate fixed-schedule case, B keeps its original timestamps and the job
finishes as soon as B ends. The modeled job still takes 90 seconds.
The second attempt spans 110–140, contributing 30 seconds of retry wall time.
The gap between attempts is excluded.

The tests compare the entire printed JSON with hand-checked values and reject
unsupported output fields and numbers. Evidence is synthetic. Actual billing
and realized savings are unknown. This example establishes no selector savings,
production performance, or shadow-mode readiness. Recorded evidence under #44
is still required.
