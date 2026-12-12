# Synthetic shadow summary view

From the repository root run:

```sh
python3 -B -m unittest discover -s services/shadow/summaryview -v
```

Requires Python 3.10 or later. The command compares the text returned by
`summary.render(head, evidence)` with hand-written goldens, entirely offline.

Supply a full lowercase Git object ID (40 or 64 hex digits) and an optional synthetic comparison for that
head. The caller joins the evidence, removes duplicate deliveries, and supplies
one miss per distinct failed, unselected execution in display order. Attempt
numbers start at one. A failed retry contributes its own row and count. Each row displays its supplied flaky classification
(`flaky`, `non_flaky`, or `unknown`). Omitted classifications default to
`unknown` on every attempt.

Mark evidence complete only after verifying the entire comparison. An empty
tuple then proves zero. A missing collection or a different head leaves the
total unknown. A partial collection reports each observed miss as part of a
lower bound. This fixture exercises presentation only. Product acceptance
requires validating miss accounting against real full runs.
