# Expected nightly evidence

From the repository root, run the offline suite with Python 3.10 or newer.

```sh
python3 -B -m unittest discover -s services/safetynet/nightstate -v
```

Call `nightstate.evaluate` with the expected revision, run and window binding, the entire expected suite and its selected subset, a configured deadline, an as-of minute, and synthetic snapshots. Minutes are elapsed from the expected start. Binding fields are exact opaque identifiers. Only snapshots for all three identifiers received by the as-of minute contribute.

A full snapshot contains pass/fail results for every expected test. Separate partial snapshots never establish completion. Observed counts include every distinct failed (test, attempt) across bound deliveries, including earlier failures followed by passing retries. Replaying an attempt adds nothing. Inconsistent outcomes for the same attempt raise ValueError. Supply stable, positive attempt numbers across deliveries.

The alert minute records the deadline if evidence was outstanding after processing arrivals at that minute. Late completion retains this alert. Final counts stay unknown (None) until full evidence arrives. The tests read the hand-checked checkpoints from the merged #53 fixture and independently exercise binding and retry behavior. This evidence covers synthetic state calculation only. Product acceptance requires detection and attribution of real misses within 24 hours.
