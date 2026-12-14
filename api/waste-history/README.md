# Waste history v1 — offline review draft

Run `python3 -I -B test_contract.py -v` from this directory. This synthetic example is a candidate for Lead review under #283. Field names are provisional.

The input is a normalized projection of api/history/transcript.json, Git blob afed28c20367ec4b3e35a30bf7068bef6f284b97. Only the successful page deliveries contribute rows. Origin and quantity are separate: these are observed job-seconds within a synthetic example. The bound scope is provider, repository and UTC job-start window [Nov 1, Dec 1) 2026. A start at the left boundary qualifies. Count the full observed duration even if its end crosses the right boundary.

Each identity inherits the envelope provider and repo and supplies workflow, run, attempt and job. The independent expected_roster is a hand enumeration of the pinned case, separate from the delivered rows. Compare identity sets before accepting a subtotal. Identical redelivery counts once. Distinct retries survive. Duplicate terminal timing disagreements invalidate only that execution's timing.

A completed status is independent evidence of completion. A validated equal start and end measures zero. An absent end is null with missing_end. A reversed interval retains the validated start and identity, with null end and invalid_interval. The #374 adapter case reports partial traversal. Matching the fixture roster or measuring every delivered job cannot promote that state. The pinned transcript ends in a terminal page; this alone supplies no retention proof.

Five deliveries represent four known completed executions. Two timed executions contribute 61 and 2 seconds; the second is the explicitly identified retry. The full duration is unknown. The priced numerator is zero over four known jobs because price inputs are absent. Unassigned attribution and actual billing remain unknown. No occurrence-level attribution is asserted. This fixture measures neither product latency nor live coverage.

The complete controls use separate, hand-authored synthetic proof records for the empty and three-job cases. Each record binds the capture ID, scope and exact execution roster and attests exhaustive traversal and retention. The pinned transcript has no such record. A terminal page, a cleared reason or a matching subtotal cannot supply that evidence. Deliveries with different verified timestamps conflict even when their elapsed seconds match.
