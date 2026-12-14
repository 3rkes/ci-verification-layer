# Simulated waste report budget

From this directory run `npm ci --offline --ignore-scripts --no-audit --no-fund` and `npm test`. The existing Integration dispatcher can run the same named TAP cases using its normal npm ci and npm test steps.

The public fixture function accepts ordered [event, millisecond] pairs on one scripted monotonic timeline and a fake output receipt. The terminal marker records when finalization returned, including a failure. Only explicit successful finalization of a complete report qualifies. The strict 900,000 ms limit applies to the difference between endpoints, including idle gaps and overlapping work.

For a future authorized measurement, start one monotonic elapsed timer at user invocation before setup, queueing or collection. Stop only when the complete report is visible at its final local path and the writer has confirmed durable completion, including required flush, close, publication and filesystem durability acknowledgement. Record both endpoints, report completeness and writer outcome for the same invocation.

The fake receipt and scripted times exercise the decision rule in memory. They provide no evidence of actual storage durability, report correctness on real inputs or measured performance. TAP runner durations describe test execution only.
