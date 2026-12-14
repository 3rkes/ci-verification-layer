# Waste-report acceptance checklist

Use the JSON and plain-text examples independently. Both describe the same synthetic request.

- Identify `fixture/orchard` and the requested UTC interval, 2026-04-01 inclusive through 2026-05-01 exclusive.
- Read the partial status and its reason. Two of three jobs have measured durations (61 and 64 seconds). The third has no end time. The observed subtotal is 125 integer seconds.
- Find an explicit unavailable value for actual cost, unrelated-test time, agent-authored share, flaky time and estimated savings in each output. Silence or zero cannot establish these values.
- Give a reader the same subtotal and coverage but hide those five labels. Each presentation must fail independently while the other still passes.

From the repository root run `cd replay && node --test`. To reproduce only these checks run `node --test wastereportusability/report.test.js` inside replay. These hand-written examples exercise the acceptance criteria independently of the report implementation.
